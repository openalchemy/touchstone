// Command touchstone measures a generative model on the Touchstone standard
// (STANDARD.md): generate the suite, judge every picture, rate its visual
// quality and turn the run into its numbers. Every setting comes from the
// config; nothing here is specific to one model.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var version = "dev"

const usage = `touchstone — measure generative models on one fixed standard

Usage:
  touchstone init                          write config.json from the built-in example
  touchstone gen       <run>               generate the suite's pictures (resumable)
  touchstone judge     <run> [-judge name] PASS / FAIL per picture
  touchstone quality   <run> [-judge name] 1-10 visual quality per picture
  touchstone aggregate <run> [-judge name] [-vram log]
                                           summary.json, samples.json, web/*.webp
  touchstone vram      [-out file] [-every 1s]
                                           sample GPU memory on the GPU box
  touchstone version

Common flags:
  -config path   config file (default $TOUCHSTONE_CONFIG, else ./config.json)
  -runs dir      where run outputs go (default ./runs)

The judge is -judge, else $JUDGE, else judge.default in the config.
Each step skips what is already done; run it again until all pictures are covered.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}
	if err := runCmd(os.Args[1], os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "touchstone:", err)
		os.Exit(1)
	}
}

func runCmd(cmd string, args []string) error {
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	cfgFlag := fs.String("config", "", "config file")
	runsDir := fs.String("runs", "runs", "run output directory")
	judgeFlag := fs.String("judge", "", "judge name (config judge.judges)")
	vramLog := fs.String("vram", "", "VRAM sampler log for aggregate")
	out := fs.String("out", "touchstone_vram.log", "vram: log file")
	every := fs.Duration("every", time.Second, "vram: sample interval")

	// Flags may come before or after the run name.
	var pos []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return err
		}
		args = fs.Args()
		if len(args) > 0 {
			pos = append(pos, args[0])
			args = args[1:]
		}
	}

	switch cmd {
	case "version", "-version", "--version":
		fmt.Println("touchstone", version)
		return nil
	case "help", "-h", "-help", "--help":
		fmt.Print(usage)
		return nil
	case "init":
		return cmdInit(configPath(*cfgFlag))
	case "vram":
		return cmdVRAM(*out, *every)
	case "gen", "judge", "quality", "aggregate":
	default:
		fmt.Print(usage)
		return fmt.Errorf("unknown command %q", cmd)
	}
	if len(pos) != 1 {
		return fmt.Errorf("%s needs one run name (config runs[].name)", cmd)
	}
	c, err := loadConfig(configPath(*cfgFlag))
	if err != nil {
		return err
	}
	run, err := c.run(pos[0])
	if err != nil {
		return err
	}
	outdir := filepath.Join(*runsDir, run.Name)
	if err := os.MkdirAll(outdir, 0o755); err != nil {
		return err
	}
	if cmd == "gen" {
		b, err := c.prompts()
		if err != nil {
			return err
		}
		items, err := readSuite(b)
		if err != nil {
			return err
		}
		return cmdGen(c, run, outdir, items)
	}
	jname, j, err := c.judge(*judgeFlag)
	if err != nil {
		return err
	}
	switch cmd {
	case "aggregate":
		return cmdAggregate(c, run, jname, outdir, *vramLog)
	}
	b, err := c.prompts()
	if err != nil {
		return err
	}
	items, err := readSuite(b)
	if err != nil {
		return err
	}
	if cmd == "judge" {
		return cmdJudge(c, jname, j, outdir, items)
	}
	return cmdQuality(c, jname, j, outdir, items)
}
