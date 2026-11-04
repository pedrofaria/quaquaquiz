// Package web embeds the compiled frontend (dist) into the binary.
//
// This is what guarantees R7: a single file, no `dist/` beside it. The
// frontend build (`make build`) produces `web/dist` before `go build`; if it
// is missing, Go fails here explicitly, which beats serving no UI.
package web

import "embed"

// Dist holds the files of `web/dist`.
//
//go:embed all:dist
var Dist embed.FS

// FS is the embedded filesystem root (with the `dist` directory inside).
func FS() embed.FS { return Dist }
