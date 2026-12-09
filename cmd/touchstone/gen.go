package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type genRecord struct {
	Tag       string  `json:"tag"`
	N         int     `json:"n"`
	Job       string  `json:"job"`
	Status    string  `json:"status"`
	WallS     float64 `json:"wall_s"`
	Worker    string  `json:"worker,omitempty"`
	ComputeMs float64 `json:"compute_ms,omitempty"`
	Error     string  `json:"error,omitempty"`
}

func callJSON(method, url string, headers map[string]string, body any, timeout time.Duration, out any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := (&http.Client{Timeout: timeout}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		if len(b) > 300 {
			b = b[:300]
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, b)
	}
	return json.Unmarshal(b, out)
}

func cmdGen(c *Config, run *Run, outdir string, items []Item) error {
	g := c.Generation
	if err := os.MkdirAll(filepath.Join(outdir, "img"), 0o755); err != nil {
		return err
	}
	log := &jsonl{path: filepath.Join(outdir, "gen.jsonl")}
	have, err := log.done()
	if err != nil {
		return err
	}
	each(items, g.Concurrency, func(it Item) {
		if have[it.key()] {
			return
		}
		t0 := time.Now()
		body := map[string]any{"model": run.Model, "prompt": it.Prompt, "seed": g.Seed, "size": g.Size}
		for k, v := range run.ExtraBody {
			body[k] = v
		}
		hdr := map[string]string{}
		for k, v := range g.Headers {
			hdr[k] = v
		}
		if run.Worker != "" {
			hdr["X-Engine-Worker-Id"] = run.Worker
		}
		var job struct {
			ID string `json:"id"`
		}
		if err := callJSON("POST", g.BaseURL+g.Path, hdr, body, 10*time.Minute, &job); err != nil {
			fmt.Println(it.Tag, it.N, "submit failed:", err)
			return
		}
		var d struct {
			Status   string `json:"status"`
			WorkerID string `json:"worker_id"`
			Error    any    `json:"error"`
			Result   struct {
				Data []struct {
					B64 string `json:"b64_json"`
				} `json:"data"`
				Usage struct {
					ComputeMs float64 `json:"compute_ms"`
				} `json:"usage"`
			} `json:"result"`
		}
		for {
			time.Sleep(2 * time.Second)
			if err := callJSON("GET", g.BaseURL+g.PathJob+"/"+job.ID, g.Headers, nil, 10*time.Minute, &d); err != nil {
				fmt.Println(it.Tag, it.N, "poll:", err)
				continue
			}
			if d.Status == "succeeded" || d.Status == "failed" || d.Status == "canceled" {
				break
			}
		}
		rec := genRecord{Tag: it.Tag, N: it.N, Job: job.ID, Status: d.Status,
			WallS: float64(time.Since(t0).Milliseconds()) / 1000, Worker: d.WorkerID}
		if d.Status == "succeeded" && len(d.Result.Data) > 0 {
			png, err := base64.StdEncoding.DecodeString(d.Result.Data[0].B64)
			if err == nil {
				err = os.WriteFile(filepath.Join(outdir, "img", it.key()+".png"), png, 0o644)
			}
			if err != nil {
				fmt.Println(it.Tag, it.N, "save:", err)
				return
			}
			rec.ComputeMs = d.Result.Usage.ComputeMs
		} else {
			e := fmt.Sprint(d.Error)
			if len(e) > 300 {
				e = e[:300]
			}
			rec.Error = e
		}
		if err := log.append(rec); err != nil {
			fmt.Println(it.Tag, it.N, "log:", err)
		}
		fmt.Println(rec.Tag, rec.N, rec.Status, rec.ComputeMs)
	})
	return nil
}
