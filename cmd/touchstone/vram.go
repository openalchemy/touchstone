package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func smi(args ...string) string {
	out, err := exec.Command("nvidia-smi", args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// cmdVRAM samples GPU memory every interval on the GPU box that serves the run,
// until stopped (Ctrl-C or kill). Start it before `gen`, stop it right after.
// Line format: <unix> <whole GPU MiB> <pid>, <MiB>;<pid>, <MiB>;...
func cmdVRAM(out string, every time.Duration) error {
	if _, err := exec.LookPath("nvidia-smi"); err != nil {
		return fmt.Errorf("nvidia-smi not found: run this on the GPU box")
	}
	f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	fmt.Fprintf(os.Stderr, "sampling GPU memory every %s into %s; stop with Ctrl-C\n", every, out)
	for {
		gpu := smi("--query-gpu=memory.used", "--format=csv,noheader,nounits")
		apps := smi("--query-compute-apps=pid,used_memory", "--format=csv,noheader,nounits")
		apps = strings.ReplaceAll(strings.ReplaceAll(apps, "\r", ""), "\n", ";")
		if apps != "" {
			apps += ";"
		}
		if _, err := fmt.Fprintf(f, "%d %s %s\n", time.Now().Unix(), gpu, apps); err != nil {
			return err
		}
		time.Sleep(every)
	}
}
