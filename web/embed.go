package web

import "embed"

// DistFS embeds the compiled Vite + React + TypeScript static build (`web/dist/`).
// Production runs as a single Go binary with ZERO Node.js runtime dependency.
//
//go:embed all:dist
var DistFS embed.FS
