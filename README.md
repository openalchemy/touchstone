# Touchstone

[![CI](https://github.com/openalchemy/touchstone/actions/workflows/ci.yml/badge.svg)](https://github.com/openalchemy/touchstone/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/openalchemy/touchstone)](https://github.com/openalchemy/touchstone/releases/latest)
[![Build](https://github.com/openalchemy/touchstone/actions/workflows/release.yml/badge.svg)](https://github.com/openalchemy/touchstone/actions/workflows/release.yml)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux-555)](https://github.com/openalchemy/touchstone/releases)
[![Code license](https://img.shields.io/badge/code-FSL--1.1--ALv2-blue)](LICENSE)
[![Standard license](https://img.shields.io/badge/standard-CC%20BY--NC%204.0-lightgrey)](licenses/CC-BY-NC-4.0.txt)
[![OpenAlchemy Lab](https://img.shields.io/badge/results-OpenAlchemy%20Lab-1aa6c8)](https://openalchemy.io/en/lab)

**One standard for measuring image and video models, so anyone can pick the
right local model for their project.**

**Website:** [openalchemy.io](https://openalchemy.io) ·
**Lab:** [openalchemy.io/en/lab](https://openalchemy.io/en/lab) ·
**Example:** [Qwen-Image 2.1](https://openalchemy.io/en/models/image/qwen-image-2-1#benchmarks)

![Lab summary on a model page](docs/images/lab-overview.png)

## About OpenAlchemy

[OpenAlchemy](https://openalchemy.io) is a local-first AI platform: image,
video, voice, music and language models run on your own GPU, and when your
machine is not enough, the same job goes to the Grid or a provider. All your
AI, all yours.

## Why Touchstone

Open models move fast. A new image or video model comes out every few weeks,
and what is published about it is mostly specialist data: paper benchmarks,
leaderboard scores, numbers measured on someone else's hardware with settings
that are not written down. For most people that is hard to read, and it does
not answer the questions that matter when you run a model yourself:

- Will it run on my GPU, and how much memory does it need?
- How long do I wait for one picture or one clip?
- What does it cost?
- Does it do what I asked, and do the results look good?

So we started Touchstone: one fixed standard to measure image and video
models the same way, and show the results so that anyone can compare them at
a glance and choose the local model that suits their project.

Every model is measured on **six axes**:

| Axis | What it tells you |
|---|---|
| **Speed** | seconds per image (median and P95) |
| **Peak VRAM** | the GPU memory you need |
| **Cost** | free on your own GPU; the Grid price per image |
| **Prompt adherence** | how often the result does what the prompt asked (pass rate) |
| **Visual quality** | how good the pictures look, rated by AI judges and by people |
| **Consistency** | whether a character stays the same across pictures |

What makes the numbers comparable:

- **Fixed 0–100 scales.** A score never depends on which other models were
  tested, so it does not move when a new model arrives.
- **A named environment.** Every result says which GPU and runtime it was
  measured on, with the exact weights file and settings. Other hardware is
  measured the same way and shown as its own result.
- **Several named judges, side by side**, plus ratings from signed-in people
  on the same pictures. No single judge decides.
- **Every picture is published** with its verdict, so anyone can check a score.
- **Open tools and an open standard**, so anyone can rerun a model and get
  numbers that compare.

Images come first (ImageBench V1.1, 192 prompts). Video is next, on the same
six axes.

![Full benchmark: radar by judge, measured values, pass rate by category](docs/images/lab-benchmarks.png)

## Download

Get the binary for your system from
[Releases](https://github.com/openalchemy/touchstone/releases):

| System | File |
|---|---|
| Windows (x64 / ARM) | `touchstone-<version>-windows-amd64.zip` / `-windows-arm64.zip` |
| macOS (Intel / Apple silicon) | `touchstone-<version>-darwin-amd64.tar.gz` / `-darwin-arm64.tar.gz` |
| Linux (x64 / ARM) | `touchstone-<version>-linux-amd64.tar.gz` / `-linux-arm64.tar.gz` |

One file, nothing else to install. The test suite is built in. Check
downloads against `SHA256SUMS.txt`.

Or build it yourself with Go 1.26+: `go build ./cmd/touchstone`.

## Run a model

```bash
touchstone init                            # config.json: endpoints, judge keys, your run
touchstone vram -out vram.log              # on the GPU box, before gen; Ctrl-C after
touchstone gen       <run>                 # 192 images, resumable
touchstone judge     <run>                 # PASS / FAIL per image
touchstone quality   <run>                 # 1-10 per image
touchstone judge     <run> -judge qwen35   # another judge, its own files
touchstone aggregate <run> -vram vram.log  # summary.json, samples.json, web/*.webp
```

Each step skips what is already done; run it again until all 192 are covered.
Outputs go to `runs/<run>/` (`-runs` to change). The judge is `-judge`, else
`$JUDGE`, else `judge.default` in the config. A judge's API key is read from
the environment variable its config names (`key_env`).

Sample pictures are not bundled with a website: upload `runs/<run>/web/*.webp`
to `<publish.media_base>/image/<catalog_slug>/` (any object storage with a
public URL); `samples.json` already points there. Several weights setups of
one model (e.g. with and without a LoRA) each set `media_dir` in their run
(`<catalog_slug>/<setup>`) so their pictures stay apart.

## What is in this repository

- **[STANDARD.md](STANDARD.md)** — what is measured, the fixed 0–100 scales,
  the run, human ratings and what every report must name.
- **`cmd/touchstone/`** — the tool (Go, one binary for Windows, macOS and Linux).
- **`suites/imagebench-v1.1/`** — the image test suite (192 prompts and judge
  questions) by [imagebench.ai](https://imagebench.ai).
- **`config.example.json`** — every setting of the standard.

## License

- **Code** (`cmd/`, `suites/embed.go`, `embed.go`): [Functional Source License 1.1, ALv2 Future License](LICENSE)
  (FSL-1.1-ALv2). Use it for anything except a competing commercial product
  or service; each version also becomes Apache 2.0 two years after its release.
- **Standard** (`STANDARD.md`, `config.example.json`: scales, settings, judge
  prompts) and documentation: [CC BY-NC 4.0](licenses/CC-BY-NC-4.0.txt).
  Cite and use it freely for noncommercial purposes, crediting "OpenAlchemy
  Touchstone" with a link to this repository; commercial use needs a license
  from OpenAlchemy, Inc.
- **Test suite** (`suites/imagebench-v1.1/`): CC BY 4.0 by imagebench.ai,
  see [its notice](suites/imagebench-v1.1/NOTICE.md).
- **Trademarks:** "OpenAlchemy" and "Touchstone" names and logos are not
  licensed.

Copyright 2026 OpenAlchemy, Inc.
