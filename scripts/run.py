#!/usr/bin/env python3
"""Touchstone image run: generate the suite with one image model in one
environment, judge every picture (PASS / FAIL) and rate its visual quality
(1-10). Every setting comes from the config (STANDARD.md); nothing here is
specific to one model.

Config: $TOUCHSTONE_CONFIG, else config.json at the repo root (start from
config.example.json).

Usage:
  python3 scripts/run.py gen     <run name>
  python3 scripts/run.py judge   <run name>
  python3 scripts/run.py quality <run name>
Each step resumes where it stopped (records already in its .jsonl are skipped).
Judge: config judge.default, or JUDGE=<name> (judge.judges) in the environment.
Output: runs/<run name>/gen.jsonl, {judge,quality}-<judge>.jsonl and runs/<run name>/img/<tag>_<n>.png
"""
import base64, csv, io, json, os, sys, time, urllib.request
from concurrent.futures import ThreadPoolExecutor

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CFG = json.load(open(os.environ.get('TOUCHSTONE_CONFIG') or os.path.join(ROOT, 'config.json'), encoding='utf-8'))
GEN, JUD = CFG['generation'], CFG['judge']
# The judge: config judge.default, or JUDGE=<name> in the environment (e.g. JUDGE=qwen35).
JNAME = os.environ.get('JUDGE', JUD['default'])
J = JUD['judges'][JNAME]
API = GEN['base_url']
HDR = dict({'Content-Type': 'application/json'}, **GEN['headers'])


def call(method, path, body=None, extra=None, timeout=600):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(API + path, data=data, headers=dict(HDR, **(extra or {})), method=method)
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return json.load(r)


def rows():
    out = []
    for r in csv.DictReader(open(os.path.join(ROOT, CFG['suite']['prompts_file']), encoding='utf-8')):
        for n in (1, 2, 3):
            q = (r[f'question_{n}'] or '').strip() or r['vision_question_template'].replace('{prompt_excerpt}', r[f'prompt_{n}'])
            out.append({'tag': r['tag'], 'n': n, 'category': r['category'], 'subcategory': r['subcategory'],
                        'difficulty': r['difficulty'], 'prompt': r[f'prompt_{n}'], 'question': q})
    return out


def jpeg_b64(path):
    # The judge gets a JPEG: a 1024 px PNG exceeds the chat request limit (HTTP 413).
    from PIL import Image
    im = Image.open(path).convert('RGB')
    im.thumbnail((JUD['image_px'], JUD['image_px']))
    buf = io.BytesIO()
    im.save(buf, 'JPEG', quality=JUD['jpeg_quality'])
    return base64.b64encode(buf.getvalue()).decode()


def done(path, key):
    if not os.path.exists(path):
        return set()
    return {key(json.loads(l)) for l in open(path, encoding='utf-8') if l.strip()}


def append(path, rec):
    with open(path, 'a', encoding='utf-8') as f:
        f.write(json.dumps(rec, ensure_ascii=False) + '\n')


def gen(run, outdir, items):
    os.makedirs(f'{outdir}/img', exist_ok=True)
    log = f'{outdir}/gen.jsonl'
    have = done(log, lambda d: (d['tag'], d['n']))

    def one(it):
        if (it['tag'], it['n']) in have:
            return
        t0 = time.time()
        body = dict({'model': run['model'], 'prompt': it['prompt'], 'seed': GEN['seed'], 'size': GEN['size']},
                    **run.get('extra_body', {}))
        j = call('POST', GEN['path'], body, {'X-Engine-Worker-Id': run['worker']})
        while True:
            time.sleep(2)
            d = call('GET', f"{GEN['path_job']}/{j['id']}")
            if d['status'] in ('succeeded', 'failed', 'canceled'):
                break
        rec = {'tag': it['tag'], 'n': it['n'], 'job': j['id'], 'status': d['status'],
               'wall_s': round(time.time() - t0, 2), 'worker': d.get('worker_id')}
        if d['status'] == 'succeeded':
            open(f"{outdir}/img/{it['tag']}_{it['n']}.png", 'wb').write(base64.b64decode(d['result']['data'][0]['b64_json']))
            rec['compute_ms'] = d['result']['usage'].get('compute_ms')
        else:
            rec['error'] = str(d.get('error'))[:300]
        append(log, rec)
        print(rec['tag'], rec['n'], rec['status'], rec.get('compute_ms'), flush=True)

    with ThreadPoolExecutor(GEN['concurrency']) as ex:
        list(ex.map(one, items))


def ask(image_path, system, text, max_tokens):
    msgs = ([{'role': 'system', 'content': system}] if system else []) + [{'role': 'user', 'content': [
        {'type': 'image_url', 'image_url': {'url': 'data:image/jpeg;base64,' + jpeg_b64(image_path)}},
        {'type': 'text', 'text': text}]}]
    body = {'model': J['model'], 'temperature': J['temperature'], 'messages': msgs,
            J.get('token_param', 'max_tokens'): max_tokens * J.get('max_tokens_factor', 1)}
    if J.get('reasoning_effort'):
        body['reasoning_effort'] = J['reasoning_effort']
    hdr = dict({'Content-Type': 'application/json'}, **J.get('headers', {}))
    if J.get('key_env'):
        hdr['Authorization'] = 'Bearer ' + os.environ[J['key_env']]
    for _ in range(3):
        try:
            req = urllib.request.Request(J['base_url'] + J['path'], data=json.dumps(body).encode(), headers=hdr, method='POST')
            with urllib.request.urlopen(req, timeout=300) as r:
                return json.load(r)['choices'][0]['message']['content'] or ''
        except Exception as e:  # noqa: BLE001 - retried, then recorded as the answer
            err = f'ERROR {e}'
            time.sleep(10)
    return err


def judge(outdir, items):
    log = f'{outdir}/judge-{JNAME}.jsonl'
    have = done(log, lambda d: (d['tag'], d['n']))

    def one(it):
        p = f"{outdir}/img/{it['tag']}_{it['n']}.png"
        if (it['tag'], it['n']) in have or not os.path.exists(p):
            return
        text = ask(p, JUD['adherence_system'], 'Evaluation question:\n' + it['question'], JUD['adherence_max_tokens'])
        last = [l.strip().upper() for l in text.strip().splitlines() if 'VERDICT' in l.upper()]
        verdict = 'PASS' if last and 'PASS' in last[-1] else 'FAIL' if last and 'FAIL' in last[-1] else 'NONE'
        if verdict == 'NONE':  # cut off or an error: not recorded, so the next pass asks again
            print(it['tag'], it['n'], 'NONE (retry later)', flush=True)
            return
        append(log, dict(it, verdict=verdict, answer=text[-600:]))
        print(it['tag'], it['n'], verdict, flush=True)

    with ThreadPoolExecutor(J.get('concurrency', JUD['concurrency'])) as ex:
        list(ex.map(one, items))


def quality(outdir, items):
    log = f'{outdir}/quality-{JNAME}.jsonl'
    have = done(log, lambda d: (d['tag'], d['n']))

    def one(it):
        p = f"{outdir}/img/{it['tag']}_{it['n']}.png"
        if (it['tag'], it['n']) in have or not os.path.exists(p):
            return
        text = ask(p, '', JUD['quality_prompt'], JUD['quality_max_tokens'])
        score = None
        for l in reversed(text.strip().splitlines()):
            if 'SCORE' in l.upper():
                digits = ''.join(ch for ch in l.split(':')[-1] if ch.isdigit())
                score = int(digits) if digits and 1 <= int(digits) <= 10 else None
                break
        if score is None:  # not recorded: asked again on the next pass
            print(it['tag'], it['n'], 'no score (retry later)', flush=True)
            return
        append(log, {'tag': it['tag'], 'n': it['n'], 'score': score, 'answer': text[-400:]})
        print(it['tag'], it['n'], score, flush=True)

    with ThreadPoolExecutor(J.get('concurrency', JUD['concurrency'])) as ex:
        list(ex.map(one, items))


if __name__ == '__main__':
    mode, name = sys.argv[1], sys.argv[2]
    run = next(r for r in CFG['runs'] if r['name'] == name)
    outdir = os.path.join(ROOT, 'runs', name)
    os.makedirs(outdir, exist_ok=True)
    items = rows()
    {'gen': lambda: gen(run, outdir, items), 'judge': lambda: judge(outdir, items),
     'quality': lambda: quality(outdir, items)}[mode]()
