# Touchstone Image Standard v1

One fixed way to measure an image model, so results compare. Every run uses
exactly the settings below. Changing any of them starts a new version of the
standard: every published model is measured again, and versions are never
mixed in one comparison.

## 1. What is measured

Six axes, the same for every modality. There is no blended overall score.

| Axis | Measured value | How |
|---|---|---|
| Speed | seconds per image | median GPU time (`compute_ms`) over the 192 images; queue time excluded. P95 reported too |
| Peak VRAM | GB | highest GPU memory held by the image runtime's process while it generates the suite (`scripts/vram_sampler.sh`, once a second) |
| Cost | USD per image | local: $0 on your own GPU; Grid: the price of one image at its tier. The score uses the Grid price |
| Prompt adherence | pass rate | 192 images, one concrete PASS / FAIL question each (section 3) |
| Visual quality | mean rating 1–10 | each judge rates every image for technical quality, ignoring the prompt (section 3); people rate it too (section 4) |
| Consistency | likeness to reference pictures | no test set yet: reported as "not tested", never as 0 |

## 2. Scores (0–100, fixed scales)

A score never depends on which other models were tested.

| Axis | 100 | 0 | Rule |
|---|---|---|---|
| Speed | ≤ 1 s | ≥ 60 s | log: `100 · ln(worst/v) / ln(worst/best)` |
| Peak VRAM | ≤ 8 GB | ≥ 48 GB | log |
| Cost (Grid) | ≤ $0.005 | ≥ $0.10 | log. Band: low ≤ $0.02, medium ≤ $0.05, high above |
| Prompt adherence | 100 % | 0 % | the pass rate |
| Visual quality | 10 | — | mean rating × 10 |
| Consistency | — | — | set when the test exists |

## 3. The run

- **Suite:** ImageBench V1.1, 64 tests × 3 prompt variants = 192 images
  (`suites/imagebench-v1.1`, CC BY 4.0, by imagebench.ai).
- **Generation:** 1024×1024, seed 42, one image per prompt. Steps, sampler,
  CFG and the exact weights file are the ones the environment really uses,
  and are written out in the report — never "default".
- **Environment:** one GPU and one runtime per run (e.g. RTX 5090 · ComfyUI).
  Scores belong to that environment; another GPU or runtime is another run,
  measured the same way and reported separately.
- **Judges:** each judge sees only the image and the test's question (never
  the generation prompt) and must end with `VERDICT: PASS` or `VERDICT: FAIL`;
  for quality it ends with `SCORE: <1-10>`. Prompts and judge settings are in
  `config.example.json` (`judge`). Images reach the judge as 1024 px JPEG, q90.
  Each judge is reported as its own layer; the lead judge is named.
- An answer without a verdict or score is asked again, never counted.

## 4. Human ratings

Signed-in people rate the visual quality of the run's pictures 1–10, one
rating per person and picture (changeable). A picture counts once 3 people
rated it; the Human score (mean of the per-picture means) is reported once 30
pictures count. Before that, only the progress is shown.

## 5. Reporting

A report names: the standard version, the model and exact weights, the
environment (GPU · runtime), every generation setting, the suite, the date,
and each judge. Outside results (for example the imagebench.ai leaderboard)
may be shown beside ours only as a separate reference layer, with their own
model variant, settings and judge named; they are not our measurement.
