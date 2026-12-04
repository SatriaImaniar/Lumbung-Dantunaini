package static

import "embed"

// FS embeds all static assets (CSS, JS, fonts, icons) into the binary.
//
//go:embed css/* js/* fonts/* icons/*
var FS embed.FS
