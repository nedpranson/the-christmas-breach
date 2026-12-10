package templates

import "embed"

//go:embed stories/*.html
//go:embed hints/*.html
var Content embed.FS
