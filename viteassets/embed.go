package viteassets

import _ "embed"

// Manifest is replaced during the Vercel build with public/build/manifest.json.
//
//go:embed manifest.json
var Manifest []byte
