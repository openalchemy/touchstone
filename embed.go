// Package touchstone carries the example config inside the binary for `touchstone init`.
package touchstone

import _ "embed"

//go:embed config.example.json
var ConfigExample []byte
