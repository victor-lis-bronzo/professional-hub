// Package web embute a SPA React já construída (sem Node em produção).
package web

import "embed"

//go:embed all:dist
var Dist embed.FS
