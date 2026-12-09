#!/usr/bin/env python3
"""Turn one Lab image run into its numbers, the sample pictures and the
LabRun entry for website lib/labResults.ts.

Usage: python3 scripts/aggregate.py <run name> [vram_log]
  vram_log: the sampler log copied from the GPU box (lines "<unix> <gpu MiB> <pid>, <MiB>;...");
            the peak of the run's vram_pid (config.json) is the VRAM axis.
Writes runs/<run name>/summary.json, samples.json and web/*.webp, and prints the entry.
"""
import json, os, statistics, sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
cfg = json.load(open(os.environ.get('TOUCHSTONE_CONFIG') or os.path.join(ROOT, 'config.json'), encoding='utf-8'))
name = sys.argv[1]
vram_log = sys.argv[2] if len(sys.argv) > 2 else None
run = next(r for r in cfg['runs'] if r['name'] == name)
outdir = os.path.join(ROOT, 'runs', name)
# Which judge's verdicts and ratings to read: config judge.default, or JUDGE=<name>.
JNAME = os.environ.get('JUDGE', cfg['judge']['default'])


def load(fn):
    p = os.path.join(outdir, fn)
    return [json.loads(l) for l in open(p, encoding='utf-8') if l.strip()] if os.path.exists(p) else []


gen, judge, quality = load('gen.jsonl'), load(f'judge-{JNAME}.jsonl'), load(f'quality-{JNAME}.jsonl')
TOTAL = cfg['suite']['images']
ok = [g for g in gen if g['status'] == 'succeeded' and g.get('compute_ms')]
secs = sorted(g['compute_ms'] / 1000 for g in ok)
p95 = secs[min(len(secs) - 1, int(round(0.95 * (len(secs) - 1))))] if secs else None

# A prompt whose image failed to generate, or whose verdict is missing, counts as FAIL.
passed = {(j['tag'], j['n']) for j in judge if j['verdict'] == 'PASS'}
cats = {}
for j in judge:
    c = cats.setdefault(j['category'].title(), [0, 0])
    c[1] += 1
    c[0] += (j['tag'], j['n']) in passed
scores = [q['score'] for q in quality if q.get('score')]

peak_gb = None
if vram_log and ok:
    # The sampler runs only while the run is generating (started before, stopped after).
    peak = 0
    for line in open(vram_log, encoding='utf-8'):
        parts = line.split(' ', 2)
        if len(parts) < 3:
            continue
        for app in parts[2].strip().split(';'):
            if ',' in app:
                pid, mib = app.split(',')
                if pid.strip() == str(run.get('vram_pid', '')).strip():
                    peak = max(peak, int(mib.strip()))
    peak_gb = round(peak / 1024, 1) if peak else None

grid = cfg['price']['grid_usd_per_image'][run['price_tier']]
measures = {
    'speed': {'value': round(statistics.median(secs), 2), 'display': f"{statistics.median(secs):.1f} s / image",
              'detail': f"Median of {len(secs)} images, P95 {p95:.1f} s"} if secs else None,
    'vram': {'value': peak_gb, 'display': f"{peak_gb} GB", 'detail': 'Peak of the image runtime process (ComfyUI) during the run'} if peak_gb else None,
    'cost': {'value': grid, 'display': f"Local $0 · Grid ${grid:g}", 'detail': f"Grid: {round(grid / cfg['price']['credit_usd'])} credits per image"},
    'adherence': {'value': round(100 * len(passed) / TOTAL, 1), 'display': f"{100 * len(passed) / TOTAL:.0f}%",
                  'detail': f"{len(passed)} of {TOTAL} passed"} if judge else None,
    'quality': {'value': round(statistics.mean(scores), 2), 'display': f"{statistics.mean(scores):.1f} / 10",
                'detail': f"Mean of {len(scores)} ratings"} if scores else None,
}
measures = {k: v for k, v in measures.items() if v}
summary = {
    'modality': 'image', 'model': run['catalog_slug'], 'date': run['date'], 'gpu': run['gpu'],
    'runtime': run['runtime'], 'settings': run['settings_display'], 'suite': cfg['suite']['display'],
    'measures': measures,
    'categories': [{'name': k, 'pass': v[0], 'total': v[1]} for k, v in cats.items()],
    'counts': {'generated': len(ok), 'judged': len(judge), 'rated': len(scores), 'failed_generations': len(gen) - len(ok)},
}
json.dump(summary, open(os.path.join(outdir, 'summary.json'), 'w', encoding='utf-8'), indent=2, ensure_ascii=False)

# Sample pictures for the website carousel: 768 px WebP under <outdir>/web/, and
# their list (website lib/lab-samples/<slug>.json), in suite order.
from PIL import Image
web = os.path.join(outdir, 'web')
os.makedirs(web, exist_ok=True)
verdicts = {(j['tag'], j['n']): j for j in judge}
samples = []
for j in sorted(verdicts.values(), key=lambda d: (d['category'], d['tag'], d['n'])):
    png = os.path.join(outdir, 'img', f"{j['tag']}_{j['n']}.png")
    if not os.path.exists(png):
        continue
    name_webp = f"{j['tag']}_{j['n']}.webp"
    im = Image.open(png).convert('RGB')
    im.thumbnail((768, 768))
    im.save(os.path.join(web, name_webp), 'WEBP', quality=78, method=6)
    samples.append({'src': f"/lab/image/{run['catalog_slug']}/{name_webp}", 'category': j['category'].title(),
                    'subcategory': j['subcategory'].title(), 'difficulty': j['difficulty'], 'prompt': j['prompt'],
                    'verdict': 'PASS' if j['verdict'] == 'PASS' else 'FAIL'})
json.dump(samples, open(os.path.join(outdir, 'samples.json'), 'w', encoding='utf-8'), indent=1, ensure_ascii=False)
entry = {k: v for k, v in summary.items() if k != 'counts'}
print(json.dumps(summary['counts']))
print('  ' + json.dumps(entry, ensure_ascii=False, indent=2).replace('\n', '\n  ') + ',')
