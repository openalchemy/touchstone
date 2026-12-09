package main

import (
	"encoding/json"
	"testing"

	touchstone "github.com/openalchemy/touchstone"
	"github.com/openalchemy/touchstone/suites"
)

func TestParseVerdict(t *testing.T) {
	cases := map[string]string{
		"The text is correct.\nVERDICT: PASS":     "PASS",
		"Misspelled.\nVERDICT: FAIL":              "FAIL",
		"verdict: pass\nmore text\nVerdict: Fail": "FAIL",
		"cut off before the verdict":              "",
		"ERROR HTTP 500: upstream":                "",
	}
	for in, want := range cases {
		if got := parseVerdict(in); got != want {
			t.Errorf("parseVerdict(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseScore(t *testing.T) {
	cases := map[string]int{
		"Clean and sharp.\nSCORE: 8": 8,
		"score: 10":                  10,
		"SCORE: 0":                   0,
		"SCORE: 11":                  0,
		"no score here":              0,
	}
	for in, want := range cases {
		if got := parseScore(in); got != want {
			t.Errorf("parseScore(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestEmbeddedSuiteAndConfig(t *testing.T) {
	var c Config
	if err := json.Unmarshal(touchstone.ConfigExample, &c); err != nil {
		t.Fatalf("config.example.json: %v", err)
	}
	b, ok := suites.Files[c.Suite.PromptsFile]
	if !ok {
		t.Fatalf("suite %s is not embedded", c.Suite.PromptsFile)
	}
	items, err := readSuite(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != c.Suite.Images {
		t.Fatalf("suite has %d pictures, config says %d", len(items), c.Suite.Images)
	}
	for _, it := range items {
		if it.Prompt == "" || it.Question == "" {
			t.Fatalf("%s has no prompt or question", it.key())
		}
	}
	if _, _, err := c.judge(""); err != nil {
		t.Fatal(err)
	}
}

func TestMedianAndTitle(t *testing.T) {
	if m := median([]float64{3, 1, 2, 4}); m != 2.5 {
		t.Errorf("median = %v", m)
	}
	if s := title("text rendering"); s != "Text Rendering" {
		t.Errorf("title = %q", s)
	}
}
