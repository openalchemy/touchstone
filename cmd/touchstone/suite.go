package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
)

// Item is one picture of the suite: a row's prompt n (1-3) and its judge question.
type Item struct {
	Tag         string `json:"tag"`
	N           int    `json:"n"`
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	Difficulty  string `json:"difficulty"`
	Prompt      string `json:"prompt"`
	Question    string `json:"question"`
}

func (it Item) key() string { return fmt.Sprintf("%s_%d", it.Tag, it.N) }

func readSuite(b []byte) ([]Item, error) {
	r := csv.NewReader(bytes.NewReader(b))
	recs, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("suite csv: %w", err)
	}
	if len(recs) < 2 {
		return nil, fmt.Errorf("suite csv is empty")
	}
	col := map[string]int{}
	for i, h := range recs[0] {
		col[strings.TrimPrefix(h, string(rune(0xFEFF)))] = i
	}
	get := func(row []string, name string) string {
		if i, ok := col[name]; ok && i < len(row) {
			return row[i]
		}
		return ""
	}
	var out []Item
	for _, row := range recs[1:] {
		for n := 1; n <= 3; n++ {
			prompt := get(row, fmt.Sprintf("prompt_%d", n))
			q := strings.TrimSpace(get(row, fmt.Sprintf("question_%d", n)))
			if q == "" {
				q = strings.ReplaceAll(get(row, "vision_question_template"), "{prompt_excerpt}", prompt)
			}
			out = append(out, Item{Tag: get(row, "tag"), N: n, Category: get(row, "category"),
				Subcategory: get(row, "subcategory"), Difficulty: get(row, "difficulty"), Prompt: prompt, Question: q})
		}
	}
	return out, nil
}

// jsonl is an append-only record file; each step skips the keys already in it.
type jsonl struct {
	path string
	mu   sync.Mutex
}

func readJSONL[T any](path string) ([]T, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []T
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var v T
		if err := json.Unmarshal(line, &v); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		out = append(out, v)
	}
	return out, sc.Err()
}

func (j *jsonl) done() (map[string]bool, error) {
	recs, err := readJSONL[struct {
		Tag string `json:"tag"`
		N   int    `json:"n"`
	}](j.path)
	have := map[string]bool{}
	for _, r := range recs {
		have[fmt.Sprintf("%s_%d", r.Tag, r.N)] = true
	}
	return have, err
}

func (j *jsonl) append(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	f, err := os.OpenFile(j.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	return err
}

// each runs fn over items with n workers.
func each(items []Item, n int, fn func(Item)) {
	if n < 1 {
		n = 1
	}
	ch := make(chan Item)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for it := range ch {
				fn(it)
			}
		}()
	}
	for _, it := range items {
		ch <- it
	}
	close(ch)
	wg.Wait()
}
