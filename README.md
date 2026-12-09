# Touchstone

The evaluation tools and standard behind [OpenAlchemy Lab](https://openalchemy.io/en/lab):
one fixed way to measure generative models — speed, peak VRAM, cost, prompt
adherence, visual quality and consistency — in a named environment (GPU ·
runtime), judged by named judges and by people.

- **[STANDARD.md](STANDARD.md)** — what is measured, the fixed 0–100 scales,
  the run, human ratings and what every report must name.
- **`scripts/`** — the runner (`run.py gen | judge | quality`), the VRAM
  sampler and `aggregate.py` (numbers, sample pictures, report entry).
- **`suites/imagebench-v1.1/`** — the image test suite (192 prompts and judge
  questions) by [imagebench.ai](https://imagebench.ai).
- **`config.example.json`** — every setting of the standard; copy it to
  `config.json` and fill in your endpoints.

## Run a model

```bash
cp config.example.json config.json            # endpoints, judge keys, your run
bash scripts/vram_sampler.sh vram.log &        # on the GPU box, before gen
python3 scripts/run.py gen     <run>           # 192 images, resumable
python3 scripts/run.py judge   <run>           # PASS / FAIL per image
python3 scripts/run.py quality <run>           # 1-10 per image
JUDGE=qwen35 python3 scripts/run.py judge <run> # another judge, its own files
python3 scripts/aggregate.py <run> vram.log    # summary.json, samples.json, web/*.webp
```

Each step skips what is already done; run it again until all 192 are covered.
Outputs go to `runs/<run>/` (not committed).

## License

- **Code** (`scripts/`): [Functional Source License 1.1, ALv2 Future License](LICENSE)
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
