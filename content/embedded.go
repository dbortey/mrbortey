package content

import "embed"

//go:embed *.json pages/*.json
var embeddedFiles embed.FS
