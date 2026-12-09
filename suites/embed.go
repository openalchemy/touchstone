// Package suites carries the test suites inside the touchstone binary, so a
// downloaded binary runs without the repository.
package suites

import _ "embed"

// ImageBenchV11 is suites/imagebench-v1.1/prompts.csv (CC BY 4.0, imagebench.ai).
//
//go:embed imagebench-v1.1/prompts.csv
var ImageBenchV11 []byte

// Files maps a config prompts_file path to its embedded copy.
var Files = map[string][]byte{
	"suites/imagebench-v1.1/prompts.csv": ImageBenchV11,
}
