package db_test

import (
	"context"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/satriaimaniar/lumbung/internal/platform/db"
	sqlc "github.com/satriaimaniar/lumbung/internal/platform/db/sqlc"
	"github.com/satriaimaniar/lumbung/internal/platform/uuidv7"
)

func getTestURLs(t *testing.T) (appURL, migratorURL, backupURL string) {
	t.Helper()
	appURL = os.Getenv("TEST_APP_DATABASE_URL")
	if appURL == "" {
		appURL = "postgres://lumbung_app:dev_app_pass@localhost:5432/lumbung?sslmode=disable"
	}
	migratorURL = os.Getenv("TEST_MIGRATOR_DATABASE_URL")
	if migratorURL == "" {
		migratorURL = "postgres://lumbung_migrator:dev_migrator_pass@localhost:5432/lumbung?sslmode=disable"
	}
	backupURL = os.Getenv("TEST_BACKUP_DATABASE_URL")
	if backupURL == "" {
		backupURL = "postgres://lumbung_backup:dev_backup_pass@localhost:5432/lumbung?sslmode=disable"
	}
	return appURL, migratorURL, backupURL
}

func TestRLSAndSecurityIntegration(t *testing.T) {
	ctx := context.Background()
	appURL, migratorURL, backupURL := getTestURLs(t)

	migPool, err := db.NewPool(ctx, migratorURL)
	if err != nil {
		t.Skipf("PostgreSQL tidak tersedia untuk integration test: %v", err)
	}
	defer migPool.Close()

	appPool, err := db.NewPool(ctx, appURL)
	if err != nil {
		t.Fatalf("connect as lumbung_app: %v", err)
	}
	defer appPool.Close()

	// Seed 2 isolated farms, 2 users, 1 facility each, 1 flock in Farm A
	farmA := uuidv7.New()
	farmB := uuidv7.New()
	userA := uuidv7.New()
	userB := uuidv7.New()
	facA := uuidv7.New()
	facB := uuidv7.New()
	speciesA := uuidv7.New()
	flockA := uuidv7.New()

	err = db.WithTx(ctx, migPool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, e := tx.Exec(ctx, `INSERT INTO farms (id, name, slug) VALUES ($1, 'Farm A Test', $2), ($3, 'Farm B Test', $4)`,
			farmA, "farm-a-"+farmA.String()[:8], farmB, "farm-b-"+farmB.String()[:8]); e != nil {
			return e
		}
		if _, e := tx.Exec(ctx, `INSERT INTO users (id, username, display_name, password_hash) VALUES ($1, $2, 'User A', 'hashA'), ($3, $4, 'User B', 'hashB')`,
			userA, "usera_"+userA.String()[:8], userB, "userb_"+userB.String()[:8]); e != nil {
			return e
		}
		if _, e := tx.Exec(ctx, `INSERT INTO memberships (id, user_id, farm_id, role, is_default) VALUES ($1, $2, $3, 'owner', true), ($4, $5, $6, 'owner', true)`,
			uuidv7.New(), userA, farmA, uuidv7.New(), userB, farmB); e != nil {
			return e
		}
		if _, e := tx.Exec(ctx, `INSERT INTO facilities (id, farm_id, type, name) VALUES ($1, $2, 'coop', 'Kandang A'), ($3, $4, 'coop', 'Kandang B')`,
			facA, farmA, facB, farmB); e != nil {
			return e
		}
		if _, e := tx.Exec(ctx, `INSERT INTO species (id, farm_id, name, tracking_mode) VALUES ($1, $2, 'Ayam', 'flock')`,
			speciesA, farmA); e != nil {
			return e
		}
		_, e := tx.Exec(ctx, `INSERT INTO flocks (id, farm_id, species_id, facility_id, name, initial_count, current_count, entry_date) VALUES ($1, $2, $3, $4, 'Batch 1', 100, 100, CURRENT_DATE)`,
			flockA, farmA, speciesA, facA)
		return e
	})
	if err != nil {
		t.Fatalf("seed test fixtures: %v", err)
	}

	defer func() {
		_ = db.WithTx(ctx, migPool, func(tx pgx.Tx, _ *sqlc.Queries) error {
			_, _ = tx.Exec(ctx, `DELETE FROM flock_events WHERE flock_id = $1`, flockA)
			_, _ = tx.Exec(ctx, `DELETE FROM flocks WHERE id = $1`, flockA)
			_, _ = tx.Exec(ctx, `DELETE FROM species WHERE id = $1`, speciesA)
			_, _ = tx.Exec(ctx, `DELETE FROM facilities WHERE id IN ($1, $2)`, facA, facB)
			_, _ = tx.Exec(ctx, `DELETE FROM jobs WHERE farm_id IN ($1, $2) OR type = 'test_system_job'`, farmA, farmB)
			_, _ = tx.Exec(ctx, `DELETE FROM audit_log WHERE farm_id IN ($1, $2) OR action = 'test.system'`, farmA, farmB)
			_, _ = tx.Exec(ctx, `DELETE FROM memberships WHERE user_id IN ($1, $2)`, userA, userB)
			_, _ = tx.Exec(ctx, `DELETE FROM users WHERE id IN ($1, $2)`, userA, userB)
			_, _ = tx.Exec(ctx, `DELETE FROM farms WHERE id IN ($1, $2)`, farmA, farmB)
			return nil
		})
	}()

	// 1. Default-deny: without set_config, lumbung_app sees 0 rows
	var count int
	if err := db.WithTx(ctx, appPool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		return tx.QueryRow(ctx, `SELECT COUNT(*) FROM facilities`).Scan(&count)
	}); err != nil || count != 0 {
		t.Fatalf("default-deny failed: count=%d err=%v", count, err)
	}

	// 2. Pooled connection reuse: Farm A then Farm B never leaks
	if err := db.WithFarmTx(ctx, appPool, userA, farmA, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var name string
		if e := tx.QueryRow(ctx, `SELECT name FROM facilities`).Scan(&name); e != nil {
			return e
		}
		if name != "Kandang A" {
			t.Fatalf("expected Kandang A, got %s", name)
		}
		return nil
	}); err != nil {
		t.Fatalf("farm A query failed: %v", err)
	}

	if err := db.WithFarmTx(ctx, appPool, userB, farmB, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var name string
		if e := tx.QueryRow(ctx, `SELECT name FROM facilities`).Scan(&name); e != nil {
			return e
		}
		if name != "Kandang B" {
			t.Fatalf("expected Kandang B, got %s", name)
		}
		return nil
	}); err != nil {
		t.Fatalf("farm B query failed: %v", err)
	}

	// 3. Column-level SELECT on users: password_hash must be denied for lumbung_app
	err = db.WithUserTx(ctx, appPool, userA, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var pw string
		return tx.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, userA).Scan(&pw)
	})
	if err == nil {
		t.Fatal("lumbung_app must NOT be allowed to SELECT password_hash from users")
	}

	// 4. memberships_self_read works before farm_id is set
	if err := db.WithUserTx(ctx, appPool, userA, func(tx pgx.Tx, q *sqlc.Queries) error {
		ms, e := q.ListUserMemberships(ctx, userA)
		if e != nil || len(ms) != 1 || ms[0].FarmID != farmA {
			t.Fatalf("expected 1 membership for Farm A, got %v err=%v", ms, e)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// 5. ERD v0.5: audit_log INSERT as lumbung_app (farm_id set, farm_id NULL, and cross-farm rejected)
	if err := db.WithFarmTx(ctx, appPool, userA, farmA, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, e := tx.Exec(ctx, `INSERT INTO audit_log (farm_id, user_id, action) VALUES ($1, $2, 'test.farm')`, farmA, userA); e != nil {
			return e
		}
		_, e := tx.Exec(ctx, `INSERT INTO audit_log (farm_id, user_id, action) VALUES (NULL, $1, 'test.system')`, userA)
		return e
	}); err != nil {
		t.Fatalf("audit_log INSERT failed for lumbung_app: %v", err)
	}

	err = db.WithFarmTx(ctx, appPool, userA, farmA, func(tx pgx.Tx, _ *sqlc.Queries) error {
		_, e := tx.Exec(ctx, `INSERT INTO audit_log (farm_id, user_id, action) VALUES ($1, $2, 'test.leak')`, farmB, userA)
		return e
	})
	if err == nil {
		t.Fatal("cross-farm INSERT into audit_log must be rejected by RLS")
	}

	// 6. ERD v0.5: jobs FOR ALL as lumbung_app (farm_id set, farm_id NULL, and cross-farm rejected)
	if err := db.WithFarmTx(ctx, appPool, userA, farmA, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, e := tx.Exec(ctx, `INSERT INTO jobs (id, farm_id, type) VALUES ($1, $2, 'test_farm_job')`, uuidv7.New(), farmA); e != nil {
			return e
		}
		_, e := tx.Exec(ctx, `INSERT INTO jobs (id, farm_id, type) VALUES ($1, NULL, 'test_system_job')`, uuidv7.New())
		return e
	}); err != nil {
		t.Fatalf("jobs INSERT failed for lumbung_app: %v", err)
	}

	err = db.WithFarmTx(ctx, appPool, userA, farmA, func(tx pgx.Tx, _ *sqlc.Queries) error {
		_, e := tx.Exec(ctx, `INSERT INTO jobs (id, farm_id, type) VALUES ($1, $2, 'test_leak_job')`, uuidv7.New(), farmB)
		return e
	})
	if err == nil {
		t.Fatal("cross-farm INSERT into jobs must be rejected by RLS")
	}

	// 7. login_attempts default-deny for direct SELECT + SECURITY DEFINER works
	if err := db.WithTx(ctx, appPool, func(tx pgx.Tx, q *sqlc.Queries) error {
		var c int
		if e := tx.QueryRow(ctx, `SELECT COUNT(*) FROM login_attempts`).Scan(&c); e != nil {
			return e
		}
		if c != 0 {
			t.Fatalf("direct SELECT on login_attempts must return 0 rows, got %d", c)
		}
		ip := netip.MustParseAddr("127.0.0.1")
		return q.RecordLoginAttempt(ctx, sqlc.RecordLoginAttemptParams{
			Username:      "probe",
			IpAddress:     ip,
			WasSuccessful: false,
		})
	}); err != nil {
		t.Fatalf("login_attempts test failed: %v", err)
	}

	// 8. ERD v0.5: flock_events 'count' absolute set + diff in data JSONB + unknown event_type rejected
	if err := db.WithFarmTx(ctx, appPool, userA, farmA, func(tx pgx.Tx, _ *sqlc.Queries) error {
		evtID := uuidv7.New()
		if _, e := tx.Exec(ctx, `INSERT INTO flock_events (id, farm_id, flock_id, event_type, event_date, quantity) VALUES ($1, $2, $3, 'count', now(), 97)`,
			evtID, farmA, flockA); e != nil {
			return e
		}
		var cur int
		if e := tx.QueryRow(ctx, `SELECT current_count FROM flocks WHERE id = $1`, flockA).Scan(&cur); e != nil {
			return e
		}
		if cur != 97 {
			t.Fatalf("expected current_count=97 after count event, got %d", cur)
		}
		var diff int
		if e := tx.QueryRow(ctx, `SELECT (data->>'diff')::int FROM flock_events WHERE id = $1`, evtID).Scan(&diff); e != nil {
			return e
		}
		if diff != -3 {
			t.Fatalf("expected diff=-3 in data JSONB, got %d", diff)
		}
		return nil
	}); err != nil {
		t.Fatalf("flock_events count test failed: %v", err)
	}

	err = db.WithFarmTx(ctx, appPool, userA, farmA, func(tx pgx.Tx, _ *sqlc.Queries) error {
		_, e := tx.Exec(ctx, `INSERT INTO flock_events (id, farm_id, flock_id, event_type, event_date) VALUES ($1, $2, $3, 'typo_event', now())`,
			uuidv7.New(), farmA, flockA)
		return e
	})
	if err == nil {
		t.Fatal("unknown flock event_type must be rejected by CHECK constraint")
	}

	// 9. D-030: pg_dump as lumbung_backup includes rows from BOTH Farm A and Farm B
	cmd := exec.Command("pg_dump", backupURL, "--table=facilities", "--data-only", "--inserts")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("pg_dump with lumbung_backup failed: %v\n%s", err, string(out))
	}
	dumpStr := string(out)
	if !strings.Contains(dumpStr, "Kandang A") || !strings.Contains(dumpStr, "Kandang B") {
		t.Fatalf("expected pg_dump with lumbung_backup to contain both Farm A and Farm B rows, got:\n%s", dumpStr)
	}
	_ = uuid.Nil
}
