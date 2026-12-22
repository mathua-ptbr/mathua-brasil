#!/usr/bin/env python3
# Batch pt-BR translator using DeepInfra's OpenAI-compatible API (stdlib only).
import argparse
import concurrent.futures
import copy
import glob
import hashlib
import json
import os
import pathlib
import re
import sys
import threading
import time
import urllib.error
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))
import qa_ptbr as qa  # noqa: E402

API_URL = "https://api.deepinfra.com/v1/openai/chat/completions"
DONE_KP_TRACK3B = {
    "data/lessons/kp/frac.compare.word.json",
    "data/lessons/kp/frac.div.word.json",
    "data/lessons/kp/frac.mixed.word.json",
    "data/lessons/kp/frac.mult.word.json",
    "data/lessons/kp/frac.sub.word.json",
}
HEADING_RE = re.compile(r"^##\s+(.+?)\s*$", re.M)
FENCE_RE = re.compile(r"^```[a-zA-Z0-9_-]*\n(.*?)\n```$", re.S)
THINK_RE = re.compile(r"<think>.*?</think>\s*", re.S)
LOCK = threading.Lock()


def build_system_prompt():
    glossary = (ROOT / "GLOSSARY_PT_BR.md").read_text(encoding="utf-8").strip()
    return (
        "Você é um tradutor técnico especializado em matemática escolar brasileira (pt-BR) "
        "para Ensino Fundamental, Ensino Médio e ENEM.\n\n"
        "Regras obrigatórias:\n"
        "- Traduza fielmente para português brasileiro natural, claro e didático (sem regionalismos excessivos).\n"
        "- Use vírgula decimal em prosa (ex.: 0,5; 0,75) e ponto de milhar em inteiros (ex.: 1.200).\n"
        "- Em LaTeX/KaTeX, preserve os delimitadores exatamente (\\(...\\), \\[...\\], $...$, $$...$$) "
        "e todos os comandos LaTeX intactos.\n"
        "- Preserve todos os placeholders [[var]], %s, %d, %v exatamente como no original.\n"
        "- Nunca adicione emojis.\n"
        "- Converta unidades imperiais dos EUA (inch/polegada, foot/pé, yard/jarda, mile/milha, pound/libra, "
        "ounce/onça, gallon/galão, acre, etc.) para unidades métricas equivalentes (mm, cm, m, km, g, kg, mL, L, hectare), "
        "mantendo os números/frações exatos sempre que fizer sentido.\n"
        "- Quando a entrada for JSON, responda SOMENTE com o JSON válido mantendo exatamente as mesmas chaves "
        "e comprimentos de listas. Quando a entrada for Markdown, responda SOMENTE com o Markdown traduzido, "
        "sem blocos ``` de cerca externa, mantendo exatamente a mesma quantidade e ordem de títulos # e ##.\n\n"
        "Glossário oficial do projeto:\n"
        + glossary
    )


def strip_fences(text):
    t = text.strip()
    m = FENCE_RE.match(t)
    return m.group(1).strip() if m else t


def extract_headings(md):
    return HEADING_RE.findall(md.replace("\r\n", "\n"))


def sha256_text(text):
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def call_deepinfra(api_key, model, messages, json_mode=False, temperature=0.0, timeout=90, retries=3):
    payload = {
        "model": model,
        "messages": messages,
        "temperature": temperature,
    }
    if json_mode:
        payload["response_format"] = {"type": "json_object"}
    headers = {
        "Authorization": f"Bearer {api_key}",
        "Content-Type": "application/json",
    }
    last_err = None
    for attempt in range(retries):
        req = urllib.request.Request(
            API_URL,
            data=json.dumps(payload).encode("utf-8"),
            headers=headers,
            method="POST",
        )
        t0 = time.monotonic()
        try:
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                data = json.loads(resp.read().decode("utf-8"))
            elapsed = time.monotonic() - t0
            msg = data["choices"][0]["message"]
            content = msg.get("content") or ""
            usage = data.get("usage") or {}
            details = usage.get("completion_tokens_details") or {}
            stats = {
                "prompt_tokens": usage.get("prompt_tokens", 0),
                "completion_tokens": usage.get("completion_tokens", 0),
                "reasoning_tokens": details.get("reasoning_tokens", 0) or (1 if msg.get("reasoning_content") else 0),
                "elapsed_s": round(elapsed, 2),
                "had_think_tag": "<think>" in content,
            }
            content = THINK_RE.sub("", content).strip()
            return content, stats
        except urllib.error.HTTPError as e:
            body = e.read().decode("utf-8", errors="replace")[:300]
            if e.code == 400 and json_mode and "response_format" in body.lower():
                payload.pop("response_format", None)
                json_mode = False
                continue
            last_err = f"HTTP {e.code}: {body}"
            if e.code in (429, 500, 502, 503, 504):
                time.sleep(2 ** attempt)
                continue
            raise RuntimeError(last_err) from e
        except (urllib.error.URLError, TimeoutError) as e:
            last_err = f"{type(e).__name__}: {e}"
            time.sleep(2 ** attempt)
    raise RuntimeError(f"API failed after {retries} attempts: {last_err}")


def check_vars_eq(orig_s, pt_s, label, errs):
    if sorted(qa.VAR_RE.findall(orig_s)) != sorted(qa.VAR_RE.findall(pt_s)):
        errs.append(f"{label}: [[var]] mismatch (orig={qa.VAR_RE.findall(orig_s)}, got={qa.VAR_RE.findall(pt_s)})")


def translate_with_qa(api_key, model, sys_prompt, user_prompt, validator, json_mode=False, qa_retries=2):
    messages = [
        {"role": "system", "content": sys_prompt},
        {"role": "user", "content": user_prompt},
    ]
    total_stats = {"prompt_tokens": 0, "completion_tokens": 0, "reasoning_tokens": 0, "elapsed_s": 0.0, "attempts": 0}
    last_errs = []
    for _ in range(qa_retries + 1):
        raw, st = call_deepinfra(api_key, model, messages, json_mode=json_mode)
        total_stats["prompt_tokens"] += st["prompt_tokens"]
        total_stats["completion_tokens"] += st["completion_tokens"]
        total_stats["reasoning_tokens"] += st["reasoning_tokens"]
        total_stats["elapsed_s"] = round(total_stats["elapsed_s"] + st["elapsed_s"], 2)
        total_stats["attempts"] += 1
        result, errs, warns = validator(raw)
        if not errs:
            return result, warns, total_stats
        last_errs = errs
        messages.append({"role": "assistant", "content": raw})
        messages.append({
            "role": "user",
            "content": "Corrija os seguintes erros de validação e devolva APENAS a saída completa corrigida:\n- "
            + "\n- ".join(errs),
        })
    raise RuntimeError(f"QA failed after {qa_retries + 1} attempts: {'; '.join(last_errs)}")


def translate_authored_text(api_key, model, sys_prompt, orig_md, rel_path):
    orig_h = extract_headings(orig_md)

    def validate(raw):
        out = strip_fences(raw).rstrip() + "\n"
        errs, warns = [], []
        qa.check_katex(out, rel_path, errs)
        qa.check_text_hygiene(out, rel_path, errs, warns)
        got_h = extract_headings(out)
        if len(got_h) != len(orig_h):
            errs.append(f"## heading count {len(got_h)} != {len(orig_h)} (expected {orig_h})")
        return out, errs, warns

    user_prompt = (
        f"Traduza o arquivo Markdown abaixo ({rel_path}) para pt-BR. "
        f"Mantenha exatamente {len(orig_h)} título(s) de nível ## na mesma ordem.\n\n"
        + orig_md
    )
    return translate_with_qa(api_key, model, sys_prompt, user_prompt, validate, json_mode=False)


def extract_kp_payload(orig_data):
    items = []
    for item in orig_data:
        entry = {"label": item["label"], "subgoals": list(item.get("subgoals", []))}
        vis = item.get("visual")
        if isinstance(vis, dict):
            vp = {}
            for k in ("title", "caption"):
                if k in vis:
                    vp[k] = vis[k]
            pred = vis.get("predict")
            if isinstance(pred, dict):
                pp = {}
                for k in ("question", "options", "explain"):
                    if k in pred:
                        pp[k] = pred[k]
                if pp:
                    vp["predict"] = pp
            if vp:
                entry["visual"] = vp
        items.append(entry)
    return {"items": items}


def apply_kp_payload(orig_data, payload_items, heading_map):
    out = copy.deepcopy(orig_data)
    for item, tr in zip(out, payload_items):
        item["label"] = tr["label"]
        item["subgoals"] = tr["subgoals"]
        if heading_map and item.get("section") in heading_map:
            item["section"] = heading_map[item["section"]]
        if "visual" in tr and isinstance(item.get("visual"), dict):
            tv = tr["visual"]
            for k in ("title", "caption"):
                if k in tv:
                    item["visual"][k] = tv[k]
            if "predict" in tv and isinstance(item["visual"].get("predict"), dict):
                tp = tv["predict"]
                for k in ("question", "options", "explain"):
                    if k in tp:
                        item["visual"]["predict"][k] = tp[k]
    return out


def translate_kp_data(api_key, model, sys_prompt, orig_data, rel_path, heading_map):
    payload_in = extract_kp_payload(orig_data)
    orig_items = payload_in["items"]

    def validate(raw):
        errs, warns = [], []
        try:
            parsed = json.loads(strip_fences(raw))
        except json.JSONDecodeError as e:
            return None, [f"invalid JSON: {e}"], warns
        got = parsed.get("items") if isinstance(parsed, dict) else None
        if not isinstance(got, list) or len(got) != len(orig_items):
            return None, [f"'items' must be a list of length {len(orig_items)}"], warns
        for idx, (o, g) in enumerate(zip(orig_items, got)):
            if not isinstance(g, dict):
                errs.append(f"items[{idx}] must be an object")
                continue
            if not isinstance(g.get("label"), str) or not g["label"].strip():
                errs.append(f"items[{idx}].label missing/empty")
            if not isinstance(g.get("subgoals"), list) or len(g["subgoals"]) != len(o["subgoals"]):
                errs.append(f"items[{idx}].subgoals length != {len(o['subgoals'])}")
            elif not all(isinstance(x, str) and x.strip() for x in g["subgoals"]):
                errs.append(f"items[{idx}].subgoals must be non-empty strings")
            if "visual" in o:
                gv = g.get("visual")
                if not isinstance(gv, dict):
                    errs.append(f"items[{idx}].visual missing")
                else:
                    for k in ("title", "caption"):
                        if k in o["visual"] and (not isinstance(gv.get(k), str) or not gv[k].strip()):
                            errs.append(f"items[{idx}].visual.{k} missing")
                    if "predict" in o["visual"]:
                        op, gp = o["visual"]["predict"], gv.get("predict")
                        if not isinstance(gp, dict):
                            errs.append(f"items[{idx}].visual.predict missing")
                        else:
                            for k in ("question", "explain"):
                                if k in op and (not isinstance(gp.get(k), str) or not gp[k].strip()):
                                    errs.append(f"items[{idx}].visual.predict.{k} missing")
                            if "options" in op and (
                                not isinstance(gp.get("options"), list) or len(gp["options"]) != len(op["options"])
                            ):
                                errs.append(f"items[{idx}].visual.predict.options len != {len(op['options'])}")
        if errs:
            return None, errs, warns
        merged = apply_kp_payload(orig_data, got, heading_map)
        out_text = json.dumps(merged, ensure_ascii=False, indent=2) + "\n"
        qa.check_katex(out_text, rel_path, errs)
        qa.check_text_hygiene(out_text, rel_path, errs, warns)
        return out_text, errs, warns

    user_prompt = (
        f"Traduza todos os textos do JSON abaixo ({rel_path}) para pt-BR. "
        "Devolva um objeto JSON com a chave \"items\" contendo exatamente a mesma estrutura.\n\n"
        + json.dumps(payload_in, ensure_ascii=False, indent=2)
    )
    return translate_with_qa(api_key, model, sys_prompt, user_prompt, validate, json_mode=True)


def translate_solution_data(api_key, model, sys_prompt, orig_data, rel_path):
    payload_in = {
        "setup": orig_data.get("setup", ""),
        "steps": [st.get("say", "") for st in orig_data.get("steps", [])],
        "answer": orig_data.get("answer", ""),
    }

    def validate(raw):
        errs, warns = [], []
        try:
            g = json.loads(strip_fences(raw))
        except json.JSONDecodeError as e:
            return None, [f"invalid JSON: {e}"], warns
        if not isinstance(g, dict) or set(g.keys()) != {"setup", "steps", "answer"}:
            return None, ["JSON must contain exactly keys: setup, steps, answer"], warns
        if not isinstance(g["setup"], str) or not isinstance(g["answer"], str):
            return None, ["setup and answer must be strings"], warns
        if not isinstance(g["steps"], list) or len(g["steps"]) != len(payload_in["steps"]):
            return None, [f"steps must be a list of length {len(payload_in['steps'])}"], warns
        if not all(isinstance(x, str) for x in g["steps"]):
            return None, ["every item in steps must be a string"], warns
        check_vars_eq(payload_in["setup"], g["setup"], "setup", errs)
        check_vars_eq(payload_in["answer"], g["answer"], "answer", errs)
        for i, (os_, gs_) in enumerate(zip(payload_in["steps"], g["steps"])):
            check_vars_eq(os_, gs_, f"steps[{i}]", errs)
        if errs:
            return None, errs, warns
        merged = copy.deepcopy(orig_data)
        merged["setup"] = g["setup"]
        merged["answer"] = g["answer"]
        for st, say in zip(merged["steps"], g["steps"]):
            st["say"] = say
        out_text = json.dumps(merged, ensure_ascii=False, indent=2) + "\n"
        qa.check_katex(out_text, rel_path, errs)
        qa.check_text_hygiene(out_text, rel_path, errs, warns)
        return out_text, errs, warns

    user_prompt = (
        f"Traduza os textos do JSON de solução passo a passo abaixo ({rel_path}) para pt-BR. "
        "Mantenha todos os placeholders [[var]] intactos em cada campo. "
        "Devolva SOMENTE o objeto JSON com as chaves \"setup\", \"steps\" e \"answer\".\n\n"
        + json.dumps(payload_in, ensure_ascii=False, indent=2)
    )
    return translate_with_qa(api_key, model, sys_prompt, user_prompt, validate, json_mode=True)


def load_cache(cache_path):
    done = {}
    p = pathlib.Path(cache_path)
    if p.exists():
        for line in p.read_text(encoding="utf-8").splitlines():
            if not line.strip():
                continue
            row = json.loads(line)
            done[row["path"]] = row
    return done


def append_cache(cache_path, row):
    p = pathlib.Path(cache_path)
    p.parent.mkdir(parents=True, exist_ok=True)
    with LOCK:
        with p.open("a", encoding="utf-8") as f:
            f.write(json.dumps(row, ensure_ascii=False) + "\n")


def get_heading_map(rel_kp, out_dir=None, ref="upstream-snapshot"):
    stem = pathlib.Path(rel_kp).stem
    rel_md = f"data/lessons/authored/{stem}.md"
    orig_md = qa.git_show(ref, rel_md)
    if orig_md is None:
        return {}
    tr_path = (pathlib.Path(out_dir) / rel_md) if out_dir else (ROOT / rel_md)
    if not tr_path.exists() and out_dir:
        tr_path = ROOT / rel_md
    if not tr_path.exists():
        return {}
    pt_md = tr_path.read_text(encoding="utf-8")
    oh, ph = extract_headings(orig_md), extract_headings(pt_md)
    if len(oh) != len(ph):
        raise RuntimeError(f"Heading count mismatch for {rel_md}: orig={len(oh)} vs pt={len(ph)}")
    return dict(zip(oh, ph))


def list_targets(prefix, types):
    res = {}
    if "authored" in types:
        res["authored"] = sorted(
            p for p in glob.glob(f"data/lessons/authored/{prefix}*.md")
        )
    if "kp" in types:
        res["kp"] = sorted(
            p for p in glob.glob(f"data/lessons/kp/{prefix}*.json")
            if p not in DONE_KP_TRACK3B
        )
    if "solutions" in types:
        res["solutions"] = sorted(
            p for p in glob.glob(f"data/lessons/solutions/{prefix}*.json")
        )
    return res


def run_compare(args, api_key, sys_prompt):
    stem = args.sample
    trio = [
        ("authored", f"data/lessons/authored/{stem}.md"),
        ("kp", f"data/lessons/kp/{stem}.json"),
        ("solutions", f"data/lessons/solutions/{stem}.json"),
    ]
    out_root = pathlib.Path(args.out_dir)
    out_root.mkdir(parents=True, exist_ok=True)
    summary = []
    for model in args.compare:
        slug = model.replace("/", "__")
        mdir = out_root / slug
        mdir.mkdir(parents=True, exist_ok=True)
        m_pt, m_ct, m_rt, m_el, m_err = 0, 0, 0, 0.0, 0
        for kind, rel in trio:
            src = qa.git_show(args.ref, rel) or (ROOT / rel).read_text(encoding="utf-8")
            try:
                if kind == "authored":
                    out, warns, st = translate_authored_text(api_key, model, sys_prompt, src, rel)
                elif kind == "kp":
                    hmap = get_heading_map(rel, out_dir=str(mdir), ref=args.ref)
                    out, warns, st = translate_kp_data(api_key, model, sys_prompt, json.loads(src), rel, hmap)
                else:
                    out, warns, st = translate_solution_data(api_key, model, sys_prompt, json.loads(src), rel)
                dest = mdir / rel
                dest.parent.mkdir(parents=True, exist_ok=True)
                dest.write_text(out, encoding="utf-8")
                m_pt += st["prompt_tokens"]
                m_ct += st["completion_tokens"]
                m_rt += st["reasoning_tokens"]
                m_el += st["elapsed_s"]
                print(f"[{model}] {kind} OK ({st['elapsed_s']}s, in={st['prompt_tokens']}, out={st['completion_tokens']}, think={st['reasoning_tokens']}, tries={st['attempts']}, warns={len(warns)})")
            except Exception as e:
                m_err += 1
                print(f"[{model}] {kind} ERR: {e}")
        summary.append((model, m_el, m_pt, m_ct, m_rt, m_err))
    print("\n=== Compare Summary ===")
    for model, el, pt, ct, rt, err in summary:
        print(f"  {model:36s}  {el:5.1f}s  in={pt:5d}  out={ct:5d}  think={rt:4d}  errs={err}")
    print(f"\nOutputs saved under: {out_root}")


def run_batch(args, api_key, sys_prompt):
    types = [t.strip() for t in args.types.split(",") if t.strip()]
    targets = list_targets(args.prefix, types)
    cache = load_cache(args.cache) if not args.force else {}

    pending_by_type = {}
    for kind in ("authored", "kp", "solutions"):
        if kind not in targets:
            continue
        pend = []
        for rel in targets[kind]:
            src = qa.git_show(args.ref, rel)
            if src is None:
                src = (ROOT / rel).read_text(encoding="utf-8")
            h = sha256_text(src)
            if not args.force:
                if rel in cache and cache[rel].get("src_sha256") == h:
                    continue
                cur = (ROOT / rel).read_text(encoding="utf-8")
                if cur != src:
                    continue
            pend.append((rel, src, h))
        if args.limit is not None:
            pend = pend[: args.limit]
        pending_by_type[kind] = pend

    total_files = sum(len(v) for v in pending_by_type.values())
    total_bytes = sum(len(s.encode("utf-8")) for v in pending_by_type.values() for _, s, _ in v)
    print(
        f"Targets ({args.prefix}*): "
        + ", ".join(f"{k}={len(v)}/{len(targets[k])}" for k, v in pending_by_type.items())
        + f" | pending={total_files}, bytes={total_bytes:,}"
    )
    if args.dry_run or total_files == 0:
        return

    if not args.model:
        raise SystemExit("--model is required when not using --dry-run or --compare")

    out_root = pathlib.Path(args.out_dir) if args.out_dir else ROOT
    grand_in, grand_out, grand_think, grand_err, grand_warn = 0, 0, 0, 0, 0
    t_start = time.monotonic()

    def process_one(kind, rel, src, h):
        if kind == "authored":
            out, warns, st = translate_authored_text(api_key, args.model, sys_prompt, src, rel)
        elif kind == "kp":
            hmap = get_heading_map(rel, out_dir=args.out_dir, ref=args.ref)
            out, warns, st = translate_kp_data(api_key, args.model, sys_prompt, json.loads(src), rel, hmap)
        else:
            out, warns, st = translate_solution_data(api_key, args.model, sys_prompt, json.loads(src), rel)
        dest = out_root / rel
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_text(out, encoding="utf-8")
        if not args.out_dir:
            append_cache(args.cache, {
                "path": rel,
                "src_sha256": h,
                "model": args.model,
                "prompt_tokens": st["prompt_tokens"],
                "completion_tokens": st["completion_tokens"],
                "reasoning_tokens": st["reasoning_tokens"],
                "warns": warns,
                "ts": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            })
        return rel, warns, st

    for kind in ("authored", "kp", "solutions"):
        items = pending_by_type.get(kind, [])
        if not items:
            continue
        print(f"\n--- Running {kind} ({len(items)} files, workers={args.workers}) ---")
        with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as ex:
            futs = {ex.submit(process_one, kind, rel, src, h): rel for rel, src, h in items}
            done_n = 0
            for fut in concurrent.futures.as_completed(futs):
                rel = futs[fut]
                done_n += 1
                try:
                    _, warns, st = fut.result()
                    grand_in += st["prompt_tokens"]
                    grand_out += st["completion_tokens"]
                    grand_think += st["reasoning_tokens"]
                    grand_warn += len(warns)
                    wmsg = f" WARN:{warns}" if warns else ""
                    print(f"  [{done_n}/{len(items)}] OK {rel} ({st['elapsed_s']}s, in={st['prompt_tokens']}, out={st['completion_tokens']}){wmsg}")
                except Exception as e:
                    grand_err += 1
                    print(f"  [{done_n}/{len(items)}] ERR {rel}: {e}")

    elapsed = time.monotonic() - t_start
    print(f"\nDone in {elapsed:.1f}s | in={grand_in:,} out={grand_out:,} think={grand_think:,} | errs={grand_err} warns={grand_warn}")
    sys.exit(1 if grand_err else 0)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--prefix", default="frac.")
    ap.add_argument("--types", default="authored,kp,solutions")
    ap.add_argument("--model", default="")
    ap.add_argument("--compare", nargs="+", default=[])
    ap.add_argument("--sample", default="frac.add.associative")
    ap.add_argument("--out-dir", default="")
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--limit", type=int, default=None)
    ap.add_argument("--workers", type=int, default=4)
    ap.add_argument("--force", action="store_true")
    ap.add_argument("--ref", default="upstream-snapshot")
    ap.add_argument("--cache", default=os.path.expanduser("~/.config/mathua/ptbr_cache.jsonl"))
    args = ap.parse_args()

    if args.dry_run and not args.compare:
        run_batch(args, "", "")
        return

    api_key = os.environ.get("DEEPINFRA_API_KEY", "")
    if not api_key:
        raise SystemExit("DEEPINFRA_API_KEY is not set")
    sys_prompt = build_system_prompt()
    if args.compare:
        if not args.out_dir:
            args.out_dir = "/tmp/ptbr_compare"
        run_compare(args, api_key, sys_prompt)
    else:
        run_batch(args, api_key, sys_prompt)


if __name__ == "__main__":
    main()
