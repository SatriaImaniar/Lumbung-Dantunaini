// contrast-check: verifikasi rasio kontras WCAG AA pada CSS token Lumbung.
//
// Perintah: go run ./cmd/contrast-check [path/ke/app.css]
// atau via Makefile: make contrast-check
//
// Memeriksa:
//   - Teks normal >= 4.5:1
//   - Kontrol UI / border informatif >= 3.0:1
//   - Paritas token antara tema terang, gelap eksplisit, dan gelap media query
//   - Larangan --color-text-tertiary pada aturan warna teks
//   - Larangan inline style="..." dan <script> inline di file HTML mockup
package main

import (
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// --- Luminance & contrast -------------------------------------------------

func srgbChannel(c uint8) float64 {
	v := float64(c) / 255.0
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func relativeLuminance(hexColor string) (float64, error) {
	h := strings.TrimSpace(strings.TrimPrefix(hexColor, "#"))
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return 0, fmt.Errorf("warna hex tidak didukung: %q", hexColor)
	}
	b, err := hex.DecodeString(h)
	if err != nil {
		return 0, fmt.Errorf("warna hex tidak valid: %q", hexColor)
	}
	r := srgbChannel(b[0])
	g := srgbChannel(b[1])
	bl := srgbChannel(b[2])
	return 0.2126*r + 0.7152*g + 0.0722*bl, nil
}

func contrastRatio(fg, bg string) (float64, error) {
	l1, err := relativeLuminance(fg)
	if err != nil {
		return 0, err
	}
	l2, err := relativeLuminance(bg)
	if err != nil {
		return 0, err
	}
	hi, lo := l1, l2
	if l2 > l1 {
		hi, lo = l2, l1
	}
	return (hi + 0.05) / (lo + 0.05), nil
}

// --- CSS parsing ----------------------------------------------------------

var varRE = regexp.MustCompile(`(--color-[a-z0-9-]+)\s*:\s*(#[0-9a-fA-F]{3,6})\s*;`)

func extractVars(block string) map[string]string {
	m := make(map[string]string)
	for _, sub := range varRE.FindAllStringSubmatch(block, -1) {
		m[sub[1]] = strings.ToUpper(sub[2])
	}
	return m
}

// extractBlock returns the content between the first { } after selectorPattern.
func extractBlock(css, selectorPattern string) (string, error) {
	re, err := regexp.Compile(`(?ms)` + regexp.QuoteMeta(selectorPattern) + `\s*\{([^}]*)\}`)
	if err != nil {
		return "", err
	}
	match := re.FindStringSubmatch(css)
	if match == nil {
		return "", fmt.Errorf("blok CSS tidak ditemukan untuk selector: %q", selectorPattern)
	}
	return match[1], nil
}

// extractDarkMedia returns the token block inside
// @media (prefers-color-scheme: dark) { :root:not([data-theme]) { ... } }
func extractDarkMedia(css string) (string, error) {
	re := regexp.MustCompile(`(?ms)@media\s*\(prefers-color-scheme:\s*dark\)\s*\{\s*:root:not\(\[data-theme\]\)\s*\{([^}]*)\}`)
	m := re.FindStringSubmatch(css)
	if m == nil {
		return "", fmt.Errorf("blok @media (prefers-color-scheme: dark) :root:not([data-theme]) tidak ditemukan")
	}
	return m[1], nil
}

// --- Check definitions ----------------------------------------------------

type check struct {
	label  string
	fg     string
	bg     string
	minRat float64
}

var allChecks = []check{
	// Teks utama
	{"text on bg", "--color-text", "--color-bg", 4.5},
	{"text on surface", "--color-text", "--color-surface", 4.5},
	{"text on surface-alt", "--color-text", "--color-surface-alt", 4.5},
	{"text on primary-light", "--color-text", "--color-primary-light", 4.5},
	{"text on accent-light", "--color-text", "--color-accent-light", 4.5},
	{"text on warning-light", "--color-text", "--color-warning-light", 4.5},
	{"text on danger-light", "--color-text", "--color-danger-light", 4.5},
	{"text on info-light", "--color-text", "--color-info-light", 4.5},
	// Teks sekunder (placeholder, helper, caption, nav nonaktif)
	{"text-secondary on bg", "--color-text-secondary", "--color-bg", 4.5},
	{"text-secondary on surface", "--color-text-secondary", "--color-surface", 4.5},
	{"text-secondary on surface-alt", "--color-text-secondary", "--color-surface-alt", 4.5},
	// Teks di atas tombol berwarna
	{"on-primary on primary", "--color-on-primary", "--color-primary", 4.5},
	{"on-primary on primary-hover", "--color-on-primary", "--color-primary-hover", 4.5},
	{"on-accent on accent", "--color-on-accent", "--color-accent", 4.5},
	{"on-accent on accent-hover", "--color-on-accent", "--color-accent-hover", 4.5},
	{"on-danger on danger", "--color-on-danger", "--color-danger", 4.5},
	{"on-danger on danger-hover", "--color-on-danger", "--color-danger-hover", 4.5},
	{"on-info on info", "--color-on-info", "--color-info", 4.5},
	// Link & teks semantik
	{"primary on bg", "--color-primary", "--color-bg", 4.5},
	{"primary on surface", "--color-primary", "--color-surface", 4.5},
	{"primary on surface-alt", "--color-primary", "--color-surface-alt", 4.5},
	{"primary on primary-light", "--color-primary", "--color-primary-light", 4.5},
	{"success on success-light", "--color-success", "--color-success-light", 4.5},
	{"danger on bg", "--color-danger", "--color-bg", 4.5},
	{"danger on surface", "--color-danger", "--color-surface", 4.5},
	{"danger on danger-light", "--color-danger", "--color-danger-light", 4.5},
	{"warning-text on bg", "--color-warning-text", "--color-bg", 4.5},
	{"warning-text on surface", "--color-warning-text", "--color-surface", 4.5},
	{"warning-text on warning-light", "--color-warning-text", "--color-warning-light", 4.5},
	{"info on bg", "--color-info", "--color-bg", 4.5},
	{"info on surface", "--color-info", "--color-surface", 4.5},
	{"info on info-light", "--color-info", "--color-info-light", 4.5},
	{"accent-text on bg", "--color-accent-text", "--color-bg", 4.5},
	{"accent-text on surface", "--color-accent-text", "--color-surface", 4.5},
	{"accent-text on accent-light", "--color-accent-text", "--color-accent-light", 4.5},
	// Kontrol UI non-teks & border (WCAG 1.4.11 >= 3.0:1)
	{"border-input on bg", "--color-border-input", "--color-bg", 3.0},
	{"border-input on surface", "--color-border-input", "--color-surface", 3.0},
	{"border-input on surface-alt", "--color-border-input", "--color-surface-alt", 3.0},
	{"primary UI on bg", "--color-primary", "--color-bg", 3.0},
	{"primary UI on surface", "--color-primary", "--color-surface", 3.0},
	{"danger UI on surface", "--color-danger", "--color-surface", 3.0},
	{"warning UI on warning-light", "--color-warning", "--color-warning-light", 3.0},
	{"warning UI on surface", "--color-warning", "--color-surface", 3.0},
	{"accent UI on surface", "--color-accent", "--color-surface", 3.0},
}

var requiredTokens = []string{
	"--color-bg", "--color-surface", "--color-surface-alt",
	"--color-text", "--color-text-secondary", "--color-text-tertiary",
	"--color-primary", "--color-primary-hover", "--color-on-primary", "--color-primary-light",
	"--color-accent", "--color-accent-hover", "--color-on-accent", "--color-accent-light", "--color-accent-text",
	"--color-danger", "--color-danger-hover", "--color-on-danger", "--color-danger-light",
	"--color-warning", "--color-warning-text", "--color-warning-light",
	"--color-success", "--color-success-light",
	"--color-info", "--color-on-info", "--color-info-light",
	"--color-border", "--color-border-light", "--color-border-input",
}

// --- Theme checking -------------------------------------------------------

func checkTheme(name string, tokens map[string]string) []string {
	var failures []string

	for _, tok := range requiredTokens {
		if _, ok := tokens[tok]; !ok {
			failures = append(failures, fmt.Sprintf("[%s] token hilang: %s", name, tok))
		}
	}
	if len(failures) > 0 {
		return failures
	}

	fmt.Printf("\n=== %s ===\n", name)
	for _, c := range allChecks {
		fg, fgOK := tokens[c.fg]
		bg, bgOK := tokens[c.bg]
		if !fgOK || !bgOK {
			continue // sudah dilaporkan sebagai token hilang
		}
		ratio, err := contrastRatio(fg, bg)
		if err != nil {
			failures = append(failures, fmt.Sprintf("[%s] error: %v", name, err))
			continue
		}
		status := "PASS"
		if ratio < c.minRat {
			status = "FAIL"
			failures = append(failures, fmt.Sprintf(
				"[%s] %s: %.2f:1 < %.1f:1 (%s on %s)",
				name, c.label, ratio, c.minRat, fg, bg,
			))
		}
		fmt.Printf("  [%s] %5.2f:1 (min %.1f:1) | %-38s (%s on %s)\n",
			status, ratio, c.minRat, c.label, fg, bg)
	}
	return failures
}

// --- CSS rule checks ------------------------------------------------------

var textTertiaryRE = regexp.MustCompile(`(?i)(^|[^-])color\s*:\s*var\(--color-text-tertiary\)`)

func checkCSSRules(css string) []string {
	var failures []string
	for i, line := range strings.Split(css, "\n") {
		stripped := strings.TrimSpace(line)
		if strings.HasPrefix(stripped, "/*") || strings.HasPrefix(stripped, "*") {
			continue
		}
		if strings.Contains(stripped, "--color-text-tertiary") &&
			!strings.HasPrefix(stripped, "--color-text-tertiary") {
			if textTertiaryRE.MatchString(stripped) {
				failures = append(failures, fmt.Sprintf(
					"[CSS baris %d] --color-text-tertiary dilarang untuk warna teks: %s", i+1, stripped,
				))
			}
		}
	}
	return failures
}

// --- HTML CSP checks (regex declarations) --------------------------------

var (
	inlineStyleRE = regexp.MustCompile(`(?i)\sstyle\s*=\s*["']`)
	scriptTagRE   = regexp.MustCompile(`(?i)<script\b[^>]*>`)
	inlineEventRE = regexp.MustCompile(`(?i)\son[a-z]+\s*=`)
)

// --- HTML CSP checks ------------------------------------------------------

// checkHTMLCSP scans .html files in htmlDir for forbidden inline patterns.
// File access is scoped to htmlDir via os.Root to prevent path traversal (G304/G703).
func checkHTMLCSP(htmlDir string) []string {
	var failures []string

	root, err := os.OpenRoot(htmlDir)
	if err != nil {
		return nil // direktori tidak ada atau tidak bisa dibuka, skip
	}
	defer func() { _ = root.Close() }()

	entries, err := os.ReadDir(htmlDir)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".html") {
			continue
		}
		f, err := root.Open(e.Name())
		if err != nil {
			continue
		}
		var sb strings.Builder
		buf := make([]byte, 32*1024)
		for {
			n, readErr := f.Read(buf)
			if n > 0 {
				sb.Write(buf[:n])
			}
			if readErr != nil {
				break
			}
		}
		_ = f.Close()
		src := sb.String()
		if inlineStyleRE.MatchString(src) {
			failures = append(failures, fmt.Sprintf("[%s] atribut style=\"...\" inline ditemukan — dilarang", e.Name()))
		}
		for _, tag := range scriptTagRE.FindAllString(src, -1) {
			if !strings.Contains(strings.ToLower(tag), "src=") {
				failures = append(failures, fmt.Sprintf("[%s] tag <script> inline ditemukan — dilarang", e.Name()))
				break
			}
		}
		if inlineEventRE.MatchString(src) {
			failures = append(failures, fmt.Sprintf("[%s] event handler inline (on*=) ditemukan — dilarang", e.Name()))
		}
	}
	return failures
}

// --- Token map equality --------------------------------------------------

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// --- Main ----------------------------------------------------------------

func defaultCSSPath() string {
	// Cari relatif terhadap direktori kerja saat ini
	candidates := []string{
		filepath.Join("web", "static", "css", "app.css"),
		filepath.Join("web", "static", "css", "tokens.css"),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return filepath.Join("web", "static", "css", "app.css")
}

func main() {
	cssPath := defaultCSSPath()
	if len(os.Args) > 1 {
		cssPath = os.Args[1]
	}

	// Scope CSS file read to its parent directory via os.Root to prevent
	// path traversal (gosec G304/G703, Go >=1.24 os.Root API).
	cssDir := filepath.Dir(cssPath)
	cssBase := filepath.Base(cssPath)
	cssRoot, err := os.OpenRoot(cssDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: direktori CSS tidak dapat dibuka: %s\n", cssDir)
		os.Exit(2)
	}
	defer func() { _ = cssRoot.Close() }()

	cssFile, err := cssRoot.Open(cssBase)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: file CSS tidak ditemukan: %s\n", cssPath)
		os.Exit(2)
	}
	var cssBuf strings.Builder
	readBuf := make([]byte, 64*1024)
	for {
		n, readErr := cssFile.Read(readBuf)
		if n > 0 {
			cssBuf.Write(readBuf[:n])
		}
		if readErr != nil {
			break
		}
	}
	_ = cssFile.Close()
	css := cssBuf.String()

	// Extract theme blocks
	lightBlock, err := extractBlock(css, `:root, [data-theme="light"]`)
	if err != nil {
		// Coba selector alternatif tanpa koma
		lightBlock, err = extractBlock(css, `:root`)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
			os.Exit(2)
		}
	}
	darkExplicitBlock, err := extractBlock(css, `[data-theme="dark"]`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(2)
	}
	darkMediaBlock, err := extractDarkMedia(css)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(2)
	}

	lightTokens := extractVars(lightBlock)
	darkExplicit := extractVars(darkExplicitBlock)
	darkSystem := extractVars(darkMediaBlock)

	var failures []string

	// Paritas tema gelap
	if !mapsEqual(darkExplicit, darkSystem) {
		failures = append(failures, "[PARITAS GELAP] token [data-theme=\"dark\"] tidak cocok dengan @media prefers-color-scheme: dark")
		for k, v := range darkExplicit {
			if darkSystem[k] != v {
				failures = append(failures, fmt.Sprintf("  berbeda: %s = %s (eksplisit) vs %s (media)", k, v, darkSystem[k]))
			}
		}
		for k, v := range darkSystem {
			if _, ok := darkExplicit[k]; !ok {
				failures = append(failures, fmt.Sprintf("  hanya di media: %s = %s", k, v))
			}
		}
	}

	failures = append(failures, checkTheme("TEMA TERANG", lightTokens)...)
	failures = append(failures, checkTheme("TEMA GELAP", darkExplicit)...)
	failures = append(failures, checkCSSRules(css)...)
	failures = append(failures, checkHTMLCSP(filepath.Dir(cssPath))...)

	fmt.Println("\n=== RINGKASAN ===")
	if len(failures) > 0 {
		fmt.Printf("GAGAL (%d masalah ditemukan):\n", len(failures))
		for _, f := range failures {
			fmt.Printf("  - %s\n", f)
		}
		os.Exit(1)
	}
	fmt.Println("SEMUA PEMERIKSAAN LULUS: kontras WCAG AA (>=4.5:1 teks, >=3.0:1 UI), paritas tema, dan aturan CSP HTML/CSS.")
}
