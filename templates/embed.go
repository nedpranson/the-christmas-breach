package templates

import "embed"

//go:embed challenges/*.html
//go:embed hints/*.html
var Content embed.FS
