package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/gen2brain/webp"
)

type measure struct {
	Value   float64 `json:"value"`
	Display string  `json:"display"`
	Detail  string  `json:"detail"`
}

// measures keeps the axis order of the report: speed, vram, cost, adherence, quality.
type measures struct {
	Speed     *measure `json:"speed,omitempty"`
	VRAM      *measure `json:"vram,omitempty"`
	Cost      *measure `json:"cost,omitempty"`
	Adherence *measure `json:"adherence,omitempty"`
	Quality   *measure `json:"quality,omitempty"`
}

type category struct {
	Name  string `json:"name"`
	Pass  int    `json:"pass"`
	Total int    `json:"total"`
}

type entry struct {
	Modality   string     `json:"modality"`
	Model      string     `json:"model"`
	Date       string     `json:"date"`
	GPU        string     `json:"gpu"`
	Runtime    string     `json:"runtime"`
	Settings   string     `json:"settings"`
	Suite      string     `json:"suite"`
	Measures   measures   `json:"measures"`
	Categories []category `json:"categories"`
}

type counts struct {
	Generated         int `json:"generated"`
	Judged            int `json:"judged"`
	Rated             int `json:"rated"`
	FailedGenerations int `json:"failed_generations"`
}

type summary struct {
	entry
	Counts counts `json:"counts"`
}

type sample struct {
	Src         string `json:"src"`
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	Difficulty  string `json:"difficulty"`
	Prompt      string `json:"prompt"`
	Verdict     string `json:"verdict"`
}

// title capitalizes each word the way the website's category names expect ("Text Rendering").
func title(s string) string {
	var b strings.Builder
	prev := false
	for _, r := range s {
		if unicode.IsLetter(r) {
			if prev {
				b.WriteRune(unicode.ToLower(r))
			} else {
				b.WriteRune(unicode.ToUpper(r))
			}
			prev = true
		} else {
			b.WriteRune(r)
			prev = false
		}
	}
	return b.String()
}

func round(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.RoundToEven(v*p) / p
}

func median(xs []float64) float64 {
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// peakVRAM reads the sampler log (lines "<unix> <gpu MiB> <pid>, <MiB>;...") and
// returns the peak of the run's runtime process in GB.
func peakVRAM(path, pid string) (float64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	peak := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		parts := strings.SplitN(sc.Text(), " ", 3)
		if len(parts) < 3 {
			continue
		}
		for _, app := range strings.Split(strings.TrimSpace(parts[2]), ";") {
			p, mib, ok := strings.Cut(app, ",")
			if !ok || strings.TrimSpace(p) != strings.TrimSpace(pid) {
				continue
			}
			if m, err := strconv.Atoi(strings.TrimSpace(mib)); err == nil && m > peak {
				peak = m
			}
		}
	}
	if peak == 0 {
		return 0, sc.Err()
	}
	return round(float64(peak)/1024, 1), sc.Err()
}

func writeJSON(path string, v any, indent string) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", indent)
	if err := enc.Encode(v); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func cmdAggregate(c *Config, run *Run, jname, outdir, vramLog string) error {
	gen, err := readJSONL[genRecord](filepath.Join(outdir, "gen.jsonl"))
	if err != nil {
		return err
	}
	judge, err := readJSONL[judgeRecord](filepath.Join(outdir, "judge-"+jname+".jsonl"))
	if err != nil {
		return err
	}
	quality, err := readJSONL[qualityRecord](filepath.Join(outdir, "quality-"+jname+".jsonl"))
	if err != nil {
		return err
	}
	total := c.Suite.Images

	var secs []float64
	for _, g := range gen {
		if g.Status == "succeeded" && g.ComputeMs > 0 {
			secs = append(secs, g.ComputeMs/1000)
		}
	}
	sort.Float64s(secs)

	// A prompt whose image failed to generate, or whose verdict is missing, counts as FAIL.
	passed := map[string]bool{}
	for _, j := range judge {
		if j.Verdict == "PASS" {
			passed[j.key()] = true
		}
	}
	var cats []category
	catIdx := map[string]int{}
	for _, j := range judge {
		name := title(j.Category)
		i, ok := catIdx[name]
		if !ok {
			i = len(cats)
			catIdx[name] = i
			cats = append(cats, category{Name: name})
		}
		cats[i].Total++
		if passed[j.key()] {
			cats[i].Pass++
		}
	}
	var scores []float64
	for _, q := range quality {
		if q.Score > 0 {
			scores = append(scores, float64(q.Score))
		}
	}

	var m measures
	if len(secs) > 0 {
		md := median(secs)
		p95 := secs[min(len(secs)-1, int(math.RoundToEven(0.95*float64(len(secs)-1))))]
		m.Speed = &measure{round(md, 2), fmt.Sprintf("%.1f s / image", md), fmt.Sprintf("Median of %d images, P95 %.1f s", len(secs), p95)}
	}
	if vramLog != "" && len(secs) > 0 {
		gb, err := peakVRAM(vramLog, run.VRAMPid)
		if err != nil {
			return err
		}
		if gb > 0 {
			m.VRAM = &measure{gb, num(gb) + " GB", "Peak of the image runtime process (" + run.Runtime + ") during the run"}
		}
	}
	grid, ok := c.Price.GridUSDPerImage[run.PriceTier]
	if !ok {
		return fmt.Errorf("no price.grid_usd_per_image[%q]", run.PriceTier)
	}
	cost := &measure{Value: grid, Display: "Local $0 · Grid $" + num(grid)}
	if c.Price.CreditUSD > 0 {
		cost.Detail = fmt.Sprintf("Grid: %d credits per image", int(math.RoundToEven(grid/c.Price.CreditUSD)))
	}
	m.Cost = cost
	if len(judge) > 0 && total > 0 {
		pct := 100 * float64(len(passed)) / float64(total)
		m.Adherence = &measure{round(pct, 1), fmt.Sprintf("%.0f%%", pct), fmt.Sprintf("%d of %d passed", len(passed), total)}
	}
	if len(scores) > 0 {
		var sum float64
		for _, s := range scores {
			sum += s
		}
		mean := sum / float64(len(scores))
		m.Quality = &measure{round(mean, 2), fmt.Sprintf("%.1f / 10", mean), fmt.Sprintf("Mean of %d ratings", len(scores))}
	}
	e := entry{Modality: "image", Model: run.CatalogSlug, Date: run.Date, GPU: run.GPU, Runtime: run.Runtime,
		Settings: run.SettingsDisplay, Suite: c.Suite.Display, Measures: m, Categories: cats}
	ok2 := 0
	for _, g := range gen {
		if g.Status == "succeeded" && g.ComputeMs > 0 {
			ok2++
		}
	}
	s := summary{entry: e, Counts: counts{Generated: ok2, Judged: len(judge), Rated: len(scores), FailedGenerations: len(gen) - ok2}}
	if err := writeJSON(filepath.Join(outdir, "summary.json"), s, "  "); err != nil {
		return err
	}

	// Sample pictures for the website: 768 px WebP under <outdir>/web/ and their list, in suite order.
	// Upload web/ to <publish.media_base>/image/<media_dir or catalog_slug>/; the pictures are not shipped with the site.
	web := filepath.Join(outdir, "web")
	if err := os.MkdirAll(web, 0o755); err != nil {
		return err
	}
	verdicts := map[string]judgeRecord{}
	for _, j := range judge {
		verdicts[j.key()] = j
	}
	list := make([]judgeRecord, 0, len(verdicts))
	for _, j := range verdicts {
		list = append(list, j)
	}
	sort.Slice(list, func(a, b int) bool {
		x, y := list[a], list[b]
		if x.Category != y.Category {
			return x.Category < y.Category
		}
		if x.Tag != y.Tag {
			return x.Tag < y.Tag
		}
		return x.N < y.N
	})
	mediaDir := strings.Trim(run.MediaDir, "/")
	if mediaDir == "" {
		mediaDir = run.CatalogSlug
	}
	samples := []sample{}
	for _, j := range list {
		png := filepath.Join(outdir, "img", j.key()+".png")
		im, err := loadImage(png)
		if err != nil {
			continue
		}
		name := j.key() + ".webp"
		f, err := os.Create(filepath.Join(web, name))
		if err != nil {
			return err
		}
		err = webp.Encode(f, fit(im, 768), webp.Options{Quality: 78, Method: 6})
		f.Close()
		if err != nil {
			return fmt.Errorf("webp %s: %w", name, err)
		}
		v := "FAIL"
		if j.Verdict == "PASS" {
			v = "PASS"
		}
		samples = append(samples, sample{Src: strings.TrimRight(c.Publish.MediaBase, "/") + "/image/" + mediaDir + "/" + name, Category: title(j.Category),
			Subcategory: title(j.Subcategory), Difficulty: j.Difficulty, Prompt: j.Prompt, Verdict: v})
	}
	if err := writeJSON(filepath.Join(outdir, "samples.json"), samples, " "); err != nil {
		return err
	}
	cb, _ := json.Marshal(s.Counts)
	fmt.Println(string(cb))
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("  ", "  ")
	if err := enc.Encode(e); err != nil {
		return err
	}
	fmt.Println("  " + strings.TrimRight(buf.String(), "\n") + ",")
	return nil
}
