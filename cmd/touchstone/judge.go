package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type judgeRecord struct {
	Item
	Verdict string `json:"verdict"`
	Answer  string `json:"answer"`
}

type qualityRecord struct {
	Tag    string `json:"tag"`
	N      int    `json:"n"`
	Score  int    `json:"score"`
	Answer string `json:"answer"`
}

type judgeCtx struct {
	c *Config
	j Judge
}

func tail(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[len(r)-n:])
	}
	return s
}

// ask sends one picture and a question to the judge; three tries, then the error text is the answer.
func (k judgeCtx) ask(imgPath, system, text string, maxTokens int) string {
	b64, err := jpegB64(imgPath, k.c.Judge.ImagePx, k.c.Judge.JPEGQuality)
	if err != nil {
		return "ERROR " + err.Error()
	}
	var msgs []any
	if system != "" {
		msgs = append(msgs, map[string]any{"role": "system", "content": system})
	}
	msgs = append(msgs, map[string]any{"role": "user", "content": []any{
		map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:image/jpeg;base64," + b64}},
		map[string]any{"type": "text", "text": text},
	}})
	body := map[string]any{"model": k.j.Model, "temperature": k.j.Temperature, "messages": msgs,
		k.j.TokenParam: maxTokens * k.j.MaxTokensFactor}
	if k.j.ReasoningEffort != "" {
		body["reasoning_effort"] = k.j.ReasoningEffort
	}
	hdr := map[string]string{}
	for h, v := range k.j.Headers {
		hdr[h] = v
	}
	if k.j.KeyEnv != "" {
		hdr["Authorization"] = "Bearer " + os.Getenv(k.j.KeyEnv)
	}
	var last error
	for try := 0; try < 3; try++ {
		var out struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		last = callJSON("POST", k.j.BaseURL+k.j.Path, hdr, body, 5*time.Minute, &out)
		if last == nil && len(out.Choices) > 0 {
			return out.Choices[0].Message.Content
		}
		if last == nil {
			last = fmt.Errorf("no choices in answer")
		}
		time.Sleep(10 * time.Second)
	}
	return "ERROR " + last.Error()
}

func parseVerdict(text string) string {
	var last string
	for _, l := range strings.Split(strings.TrimSpace(text), "\n") {
		if u := strings.ToUpper(strings.TrimSpace(l)); strings.Contains(u, "VERDICT") {
			last = u
		}
	}
	switch {
	case last != "" && strings.Contains(last, "PASS"):
		return "PASS"
	case last != "" && strings.Contains(last, "FAIL"):
		return "FAIL"
	}
	return ""
}

func parseScore(text string) int {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := lines[i]
		if !strings.Contains(strings.ToUpper(l), "SCORE") {
			continue
		}
		parts := strings.Split(l, ":")
		var digits strings.Builder
		for _, ch := range parts[len(parts)-1] {
			if ch >= '0' && ch <= '9' {
				digits.WriteRune(ch)
			}
		}
		n, err := strconv.Atoi(digits.String())
		if err != nil || n < 1 || n > 10 {
			return 0
		}
		return n
	}
	return 0
}

func cmdJudge(c *Config, jname string, j Judge, outdir string, items []Item) error {
	k := judgeCtx{c, j}
	log := &jsonl{path: filepath.Join(outdir, "judge-"+jname+".jsonl")}
	have, err := log.done()
	if err != nil {
		return err
	}
	each(items, j.Concurrency, func(it Item) {
		p := filepath.Join(outdir, "img", it.key()+".png")
		if _, err := os.Stat(p); have[it.key()] || err != nil {
			return
		}
		text := k.ask(p, c.Judge.AdherenceSystem, "Evaluation question:\n"+it.Question, c.Judge.AdherenceMaxTokens)
		v := parseVerdict(text)
		if v == "" { // cut off or an error: not recorded, so the next pass asks again
			fmt.Println(it.Tag, it.N, "NONE (retry later)")
			return
		}
		if err := log.append(judgeRecord{Item: it, Verdict: v, Answer: tail(text, 600)}); err != nil {
			fmt.Println(it.Tag, it.N, "log:", err)
			return
		}
		fmt.Println(it.Tag, it.N, v)
	})
	return nil
}

func cmdQuality(c *Config, jname string, j Judge, outdir string, items []Item) error {
	k := judgeCtx{c, j}
	log := &jsonl{path: filepath.Join(outdir, "quality-"+jname+".jsonl")}
	have, err := log.done()
	if err != nil {
		return err
	}
	each(items, j.Concurrency, func(it Item) {
		p := filepath.Join(outdir, "img", it.key()+".png")
		if _, err := os.Stat(p); have[it.key()] || err != nil {
			return
		}
		text := k.ask(p, "", c.Judge.QualityPrompt, c.Judge.QualityMaxTokens)
		s := parseScore(text)
		if s == 0 { // not recorded: asked again on the next pass
			fmt.Println(it.Tag, it.N, "no score (retry later)")
			return
		}
		if err := log.append(qualityRecord{Tag: it.Tag, N: it.N, Score: s, Answer: tail(text, 400)}); err != nil {
			fmt.Println(it.Tag, it.N, "log:", err)
			return
		}
		fmt.Println(it.Tag, it.N, s)
	})
	return nil
}
