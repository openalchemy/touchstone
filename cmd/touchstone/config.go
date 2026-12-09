package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	touchstone "github.com/openalchemy/touchstone"
	"github.com/openalchemy/touchstone/suites"
)

type Config struct {
	Suite struct {
		Name        string `json:"name"`
		Display     string `json:"display"`
		PromptsFile string `json:"prompts_file"`
		Images      int    `json:"images"`
	} `json:"suite"`
	Generation struct {
		BaseURL     string            `json:"base_url"`
		Path        string            `json:"path"`
		PathJob     string            `json:"path_job"`
		Headers     map[string]string `json:"headers"`
		Size        string            `json:"size"`
		Seed        int64             `json:"seed"`
		Concurrency int               `json:"concurrency"`
	} `json:"generation"`
	Publish struct {
		MediaBase string `json:"media_base"`
	} `json:"publish"`
	Price struct {
		GridUSDPerImage map[string]float64 `json:"grid_usd_per_image"`
		CreditUSD       float64            `json:"credit_usd"`
	} `json:"price"`
	Runs  []Run `json:"runs"`
	Judge struct {
		Concurrency        int              `json:"concurrency"`
		ImagePx            int              `json:"image_px"`
		JPEGQuality        int              `json:"jpeg_quality"`
		AdherenceMaxTokens int              `json:"adherence_max_tokens"`
		AdherenceSystem    string           `json:"adherence_system"`
		QualityMaxTokens   int              `json:"quality_max_tokens"`
		QualityPrompt      string           `json:"quality_prompt"`
		Default            string           `json:"default"`
		Judges             map[string]Judge `json:"judges"`
	} `json:"judge"`

	dir string // directory of the config file; relative paths resolve from here
}

type Run struct {
	Name            string         `json:"name"`
	CatalogSlug     string         `json:"catalog_slug"`
	Model           string         `json:"model"`
	Worker          string         `json:"worker"`
	GPU             string         `json:"gpu"`
	Runtime         string         `json:"runtime"`
	Weights         string         `json:"weights"`
	SettingsDisplay string         `json:"settings_display"`
	PriceTier       string         `json:"price_tier"`
	VRAMPid         string         `json:"vram_pid"`
	Date            string         `json:"date"`
	ExtraBody       map[string]any `json:"extra_body"`
	// MediaDir: where the run's sample pictures go under <media_base>/image/
	// (default catalog_slug). Give each weights setup of one model its own,
	// e.g. minimax-h3-image/stardust, so their pictures do not overwrite each other.
	MediaDir string `json:"media_dir"`
}

type Judge struct {
	Model           string            `json:"model"`
	BaseURL         string            `json:"base_url"`
	Path            string            `json:"path"`
	Headers         map[string]string `json:"headers"`
	KeyEnv          string            `json:"key_env"`
	Temperature     float64           `json:"temperature"`
	TokenParam      string            `json:"token_param"`
	ReasoningEffort string            `json:"reasoning_effort"`
	MaxTokensFactor int               `json:"max_tokens_factor"`
	Concurrency     int               `json:"concurrency"`
}

// configPath: --config, else $TOUCHSTONE_CONFIG, else ./config.json.
func configPath(flag string) string {
	if flag != "" {
		return flag
	}
	if p := os.Getenv("TOUCHSTONE_CONFIG"); p != "" {
		return p
	}
	return "config.json"
}

func loadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w (run `touchstone init` to create one)", path, err)
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	abs, _ := filepath.Abs(path)
	c.dir = filepath.Dir(abs)
	return &c, nil
}

func (c *Config) run(name string) (*Run, error) {
	for i := range c.Runs {
		if c.Runs[i].Name == name {
			return &c.Runs[i], nil
		}
	}
	return nil, fmt.Errorf("no run %q in config runs[]", name)
}

// judge picks the judge: the --judge flag, else $JUDGE, else judge.default.
func (c *Config) judge(flag string) (string, Judge, error) {
	name := flag
	if name == "" {
		name = os.Getenv("JUDGE")
	}
	if name == "" {
		name = c.Judge.Default
	}
	j, ok := c.Judge.Judges[name]
	if !ok {
		return "", j, fmt.Errorf("no judge %q in config judge.judges", name)
	}
	if j.Concurrency == 0 {
		j.Concurrency = c.Judge.Concurrency
	}
	if j.MaxTokensFactor == 0 {
		j.MaxTokensFactor = 1
	}
	if j.TokenParam == "" {
		j.TokenParam = "max_tokens"
	}
	return name, j, nil
}

// prompts reads the suite file next to the config; if it is not there, the
// copy built into the binary is used.
func (c *Config) prompts() ([]byte, error) {
	p := c.Suite.PromptsFile
	full := p
	if !filepath.IsAbs(full) {
		full = filepath.Join(c.dir, p)
	}
	if b, err := os.ReadFile(full); err == nil {
		return b, nil
	}
	if b, ok := suites.Files[strings.ReplaceAll(p, "\\", "/")]; ok {
		return b, nil
	}
	return nil, fmt.Errorf("suite prompts %s not found", p)
}

func cmdInit(path string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists", path)
	}
	if err := os.WriteFile(path, touchstone.ConfigExample, 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s: fill in your endpoints and runs[]\n", path)
	return nil
}
