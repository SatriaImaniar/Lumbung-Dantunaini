package i18n

import "fmt"

// messages holds Indonesian UI copy keyed by stable identifiers.
var messages = map[string]string{ // #nosec G101 -- string terjemahan UI Bahasa Indonesia, bukan kredensial
	"app.tagline":                  "Catatan Ternak, Kebun, dan Stok",
	"nav.dashboard":                "Beranda",
	"nav.livestock":                "Ternak",
	"nav.crops":                    "Kebun",
	"nav.inventory":                "Stok",
	"nav.finance":                  "Uang",
	"nav.tasks":                    "Tugas",
	"nav.settings":                 "Pengaturan",
	"nav.menu":                     "Menu",
	"auth.login.title":             "Masuk ke Lumbung",
	"auth.login.invalid":           "Nama pengguna atau kata sandi tidak cocok.",
	"auth.login.inactive":          "Akun ini sedang dinonaktifkan. Hubungi Pemilik usaha.",
	"auth.login.rate_limited":      "Terlalu banyak percobaan masuk yang gagal. Silakan tunggu %d detik lalu coba lagi.",
	"auth.totp.invalid":            "Kode 2FA tidak valid. Pastikan jam di HP Anda sudah tepat.",
	"auth.logout.success":          "Anda telah keluar dari aplikasi.",
	"auth.logout_all.success":      "Berhasil keluar dari semua perangkat.",
	"auth.password.changed":        "Kata sandi berhasil diperbarui.",
	"auth.password.wrong":          "Kata sandi saat ini tidak cocok.",
	"auth.reauth.required":         "Untuk keamanan, masukkan kata sandi Anda lagi sebelum melanjutkan.",
	"setup.title":                  "Pengaturan Awal Lumbung",
	"setup.invalid_token":          "Token setup tidak valid atau sudah kedaluwarsa. Buat token baru lewat terminal.",
	"setup.success":                "Akun Pemilik dan lokasi usaha pertama berhasil dibuat.",
	"err.403.title":                "Akses Ditolak",
	"err.403.body":                 "Anda tidak memiliki izin untuk membuka halaman atau melakukan tindakan ini.",
	"err.404.title":                "Halaman Tidak Ditemukan",
	"err.404.body":                 "Maaf, halaman yang Anda cari tidak ada atau sudah dipindahkan.",
	"err.500.title":                "Terjadi Gangguan",
	"err.500.body":                 "Sistem sedang mengalami kendala sementara. Coba muat ulang beberapa saat lagi.",
	"err.csrf":                     "Sesi formulir sudah kedaluwarsa. Muat ulang halaman lalu coba lagi.",
	"sync.online":                  "Online · Semua catatan tersimpan",
	"font.normal":                  "Normal",
	"font.large":                   "Besar",
	"font.xlarge":                  "Sangat besar",
	"theme.system":                 "Ikuti perangkat",
	"theme.light":                  "Terang",
	"theme.dark":                   "Gelap",
	"role.owner":                   "Pemilik",
	"role.manager":                 "Manajer",
	"role.worker":                  "Pekerja",
	"role.viewer":                  "Pengamat",
}

// T translates key into Bahasa Indonesia, formatting optional arguments.
func T(key string, args ...any) string {
	tmpl, ok := messages[key]
	if !ok {
		return key
	}
	if len(args) == 0 {
		return tmpl
	}
	return fmt.Sprintf(tmpl, args...)
}

var actionDescriptions = map[string]string{ // #nosec G101 -- deskripsi log audit Bahasa Indonesia, bukan kredensial
	"user.login":            "Masuk ke aplikasi",
	"user.login_failed":     "Percobaan masuk gagal",
	"user.logout":           "Keluar dari aplikasi",
	"user.logout_all":       "Keluar dari semua perangkat",
	"user.password_change":  "Mengubah kata sandi",
	"user.2fa_enable":       "Mengaktifkan keamanan 2FA",
	"user.2fa_disable":      "Menonaktifkan keamanan 2FA",
	"user.create":           "Menambahkan pengguna baru",
	"user.status_update":    "Mengubah status aktif pengguna",
	"user.password_reset":   "Mereset kata sandi pengguna",
	"setup.complete":        "Menyelesaikan pengaturan awal sistem",
	"preferences.update":    "Mengubah pengaturan tampilan",
}

// ActionSentence maps an audit_log action code to a plain Indonesian sentence.
func ActionSentence(action string) string {
	if s, ok := actionDescriptions[action]; ok {
		return s
	}
	return action
}
