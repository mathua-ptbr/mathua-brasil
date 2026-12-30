#!/usr/bin/env python3
"""Translate active data/concepts/*.json, data/courses.json, and data/destinations.json to pt-BR."""
import argparse
import concurrent.futures
import copy
import hashlib
import json
import os
import pathlib
import sys
import threading
import time

ROOT = pathlib.Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))
import qa_ptbr as qa  # noqa: E402
import translate_ptbr as tp  # noqa: E402

ACTIVE_CONCEPT_DOMAINS = [
    "arithmetic",
    "prealgebra",
    "algebra",
    "geometry",
    "trigonometry",
    "precalculus",
    "complex_numbers",
    "linear_algebra",
    "discrete_math",
    "statistics",
    "probability_theory",
]

ACTIVE_COURSES = {
    "4", "5", "6", "7", "8", "pa", "a1", "geo", "a2",
    "pc", "linalg", "discrete", "probstat", "cx", "prob",
}

ACTIVE_DESTINATIONS = {"linear-algebra", "probability-stats"}

UNI_CONCEPT_DOMAINS = [
    "abstract_algebra", "actuarial_math", "algebraic_geometry",
    "calc1", "calc2", "calc3", "category_theory", "classical_mechanics",
    "continuum_fluid_mechanics", "data_structures_algorithms",
    "differential_equations", "differential_geometry", "electromagnetism",
    "financial_math", "functional_analysis", "game_theory", "graph_theory",
    "information_theory", "logic", "machine_learning", "math_biology",
    "mathematical_physics", "number_theory", "numerical_analysis",
    "operations_research", "optimization", "quantum_mechanics",
    "real_analysis", "signal_control", "thermodynamics_statmech", "topology",
]

UNI_COURSES = {
    "calc1", "calc2", "calc3", "discrete2", "nt", "diffeq", "abstract",
    "abstract2", "topo", "ml", "graph", "numa", "ra", "optim", "dsa1",
    "logic", "cat", "ag", "fa", "diffgeo", "mech", "em", "thermo", "qm",
    "games", "infotheory", "fluids", "finmath", "actuarial", "mathbio",
    "sigctrl", "or", "dsa2", "mathphys",
}

UNI_DESTINATIONS = {"math-for-ml", "calculus"}

GRADE_PTBR = {
    "4th": "4º ano",
    "5th": "5º ano",
    "6th": "6º ano",
    "7th": "7º ano",
    "8th": "8º ano",
    "8th-9th": "8º–9º ano",
    "9th": "9º ano",
    "10th": "1º ano EM",
    "10th-11th": "1º–2º ano EM",
    "11th-12th": "2º–3º ano EM",
    "12th-college": "3º ano EM / Superior",
    "college": "Superior",
    "university": "Superior",
}


def sha256_str(s):
    return hashlib.sha256(s.encode("utf-8")).hexdigest()


def load_cache_map(path):
    p = pathlib.Path(path)
    out = {}
    if not p.exists():
        return out
    for line in p.read_text(encoding="utf-8").splitlines():
        if not line.strip():
            continue
        row = json.loads(line)
        out[row["key"]] = row["value"]
    return out


def append_cache_row(path, lock, key, value):
    p = pathlib.Path(path)
    p.parent.mkdir(parents=True, exist_ok=True)
    with lock:
        with p.open("a", encoding="utf-8") as fh:
            fh.write(json.dumps({"key": key, "value": value}, ensure_ascii=False) + "\n")


def translate_json_dict(api_key, model, sys_prompt, user_prompt, expected_keys, rel_label, validator, cache, cache_path, lock, force=False, qa_retries=2):
    cache_key = sha256_str(json.dumps({"model": model, "sys": sys_prompt, "user": user_prompt}, ensure_ascii=False))
    if not force and cache_key in cache:
        return cache[cache_key], {"prompt_tokens": 0, "completion_tokens": 0, "elapsed_s": 0.0, "cached": True}, []

    messages = [
        {"role": "system", "content": sys_prompt},
        {"role": "user", "content": user_prompt},
    ]
    tot_in = tot_out = 0
    tot_el = 0.0
    last_errs, last_warns = [], []
    for attempt in range(qa_retries + 1):
        content, stats = tp.call_deepinfra(api_key, model, messages, json_mode=True, temperature=0.0)
        tot_in += stats["prompt_tokens"]
        tot_out += stats["completion_tokens"]
        tot_el += stats["elapsed_s"]
        parsed, errs, warns = validator(content, expected_keys, rel_label)
        last_errs, last_warns = errs, warns
        if parsed is not None and not errs:
            append_cache_row(cache_path, lock, cache_key, parsed)
            return parsed, {"prompt_tokens": tot_in, "completion_tokens": tot_out, "elapsed_s": round(tot_el, 2), "cached": False}, warns
        messages.append({"role": "assistant", "content": content})
        messages.append({
            "role": "user",
            "content": "Corrija os seguintes erros e devolva APENAS o objeto JSON válido:\n- " + "\n- ".join(errs),
        })
    raise RuntimeError(f"{rel_label}: QA failed after retries: {last_errs}")


def validate_labels(raw, expected_keys, rel_label):
    errs, warns = [], []
    try:
        obj = json.loads(tp.strip_fences(raw))
    except json.JSONDecodeError as e:
        return None, [f"invalid JSON: {e}"], warns
    items = obj.get("items") if isinstance(obj, dict) else None
    if not isinstance(items, dict):
        return None, ["JSON must be {\"items\": {\"id\": \"pt-BR label\", ...}}"], warns
    exp = set(expected_keys)
    got = set(items.keys())
    if got != exp:
        missing = sorted(exp - got)[:5]
        extra = sorted(got - exp)[:5]
        return None, [f"keys mismatch missing={missing} extra={extra}"], warns
    for k, v in items.items():
        if not isinstance(v, str) or not v.strip():
            errs.append(f"{k}: empty or non-string label")
        else:
            qa.check_katex(v, f"{rel_label}:{k}", errs)
            qa.check_text_hygiene(v, f"{rel_label}:{k}", errs, warns)
    return (items if not errs else None), errs, warns


def validate_name_desc(raw, expected_keys, rel_label):
    errs, warns = [], []
    try:
        obj = json.loads(tp.strip_fences(raw))
    except json.JSONDecodeError as e:
        return None, [f"invalid JSON: {e}"], warns
    items = obj.get("items") if isinstance(obj, dict) else None
    if not isinstance(items, dict) or set(items.keys()) != set(expected_keys):
        return None, ["JSON must contain {\"items\": {id: {name, description}}} for exact IDs"], warns
    for k, v in items.items():
        if not isinstance(v, dict) or set(v.keys()) != {"name", "description"}:
            errs.append(f"{k}: must have exactly keys name, description")
            continue
        for fld in ("name", "description"):
            s = v[fld]
            if not isinstance(s, str) or not s.strip():
                errs.append(f"{k}.{fld}: empty or non-string")
            else:
                qa.check_katex(s, f"{rel_label}:{k}.{fld}", errs)
                qa.check_text_hygiene(s, f"{rel_label}:{k}.{fld}", errs, warns)
    return (items if not errs else None), errs, warns


def translate_concepts(concept_domains, args, api_key, sys_prompt, cache, lock):
    tasks = []
    domains = {}
    for d in concept_domains:
        p = ROOT / "data" / "concepts" / f"{d}.json"
        rows = json.loads(p.read_text(encoding="utf-8"))
        domains[d] = (p, rows)
        for i in range(0, len(rows), args.chunk_size):
            chunk = rows[i:i + args.chunk_size]
            tasks.append((d, i, chunk))

    def work(task):
        d, offset, chunk = task
        src = {r["id"]: r["label"] for r in chunk}
        prompt = (
            "Traduza para português brasileiro (pt-BR) os rótulos concisos de conceitos matemáticos abaixo. "
            "Mantenha as chaves (IDs) exatamente iguais, preserve notação matemática/símbolos/siglas "
            "(como MDC, MMC, SVG etc. conforme o glossário), não adicione ponto final se não houver no original, "
            "use vírgula decimal se houver decimais e não use emojis.\n"
            "Responda APENAS com JSON no formato {\"items\": {\"<id>\": \"<rótulo pt-BR>\", ...}}.\n\n"
            + json.dumps({"items": src}, ensure_ascii=False, indent=2)
        )
        res, st, warns = translate_json_dict(
            api_key, args.model, sys_prompt, prompt, list(src.keys()),
            f"concepts/{d}.json[{offset}]", validate_labels,
            cache, args.cache, lock, force=args.force,
        )
        return d, res, st, warns

    merged = {d: {} for d in concept_domains}
    tot_in = tot_out = cached_n = warn_n = 0
    all_warns = []
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as ex:
        for d, res, st, warns in ex.map(work, tasks):
            merged[d].update(res)
            tot_in += st["prompt_tokens"]
            tot_out += st["completion_tokens"]
            if st["cached"]:
                cached_n += 1
            if warns:
                warn_n += len(warns)
                all_warns.extend(warns[:3])

    for d in concept_domains:
        p, rows = domains[d]
        out_rows = copy.deepcopy(rows)
        for r in out_rows:
            r["label"] = merged[d][r["id"]]
        if not args.dry_run:
            p.write_text(json.dumps(out_rows, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        sample = [(r["id"], r["label"]) for r in out_rows[:2]]
        print(f"  concepts/{d:20s}: {len(out_rows):3d} labels | sample={sample}")
    print(f"concepts summary: chunks={len(tasks)} cached={cached_n} in={tot_in} out={tot_out} warns={warn_n}")
    for w in all_warns[:10]:
        print("  WARN:", w)


def translate_catalog_file(rel_path, active_ids, map_grade, args, api_key, sys_prompt, cache, lock):
    p = ROOT / rel_path
    rows = json.loads(p.read_text(encoding="utf-8"))
    src = {
        r["id"]: {"name": r["name"], "description": r["description"]}
        for r in rows if r["id"] in active_ids
    }
    prompt = (
        "Traduza para português brasileiro (pt-BR) os campos 'name' e 'description' dos itens de catálogo abaixo "
        "(cursos/trilhas de matemática para estudantes brasileiros). Mantenha as chaves (IDs) exatamente iguais. "
        "Para nomes de séries americanas como '4th Grade Math', use 'Matemática — 4º ano' (e para 'Prealgebra' use 'Pré-álgebra', "
        "'Algebra I' use 'Álgebra I', 'Algebra II' use 'Álgebra II', 'Precalculus' use 'Pré-cálculo'). Não use emojis.\n"
        "Responda APENAS com JSON no formato {\"items\": {\"<id>\": {\"name\": \"...\", \"description\": \"...\"}, ...}}.\n\n"
        + json.dumps({"items": src}, ensure_ascii=False, indent=2)
    )
    res, st, warns = translate_json_dict(
        api_key, args.model, sys_prompt, prompt, list(src.keys()),
        rel_path, validate_name_desc, cache, args.cache, lock, force=args.force,
    )
    out_rows = copy.deepcopy(rows)
    for r in out_rows:
        if r["id"] in res:
            r["name"] = res[r["id"]]["name"]
            r["description"] = res[r["id"]]["description"]
            if map_grade and r.get("grade") in GRADE_PTBR:
                r["grade"] = GRADE_PTBR[r["grade"]]
    if not args.dry_run:
        p.write_text(json.dumps(out_rows, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"  {rel_path}: {len(res)} active entries | in={st['prompt_tokens']} out={st['completion_tokens']} cached={st['cached']} warns={len(warns)}")
    for r in out_rows:
        if r["id"] in res:
            g = f" [{r['grade']}]" if map_grade else ""
            print(f"    {r['id']:18s}{g}: {r['name']} — {r['description'][:70]}")
    for w in warns[:5]:
        print("  WARN:", w)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--model", default="deepseek-ai/DeepSeek-V4.1-Flash")
    ap.add_argument("--only", default="concepts,courses,destinations")
    ap.add_argument("--scope", choices=["school", "university", "all"], default="school")
    ap.add_argument("--chunk-size", type=int, default=60)
    ap.add_argument("--workers", type=int, default=4)
    ap.add_argument("--force", action="store_true")
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--cache", default=os.path.expanduser("~/.config/mathua/ptbr_catalog_cache.jsonl"))
    args = ap.parse_args()

    api_key = os.environ.get("DEEPINFRA_API_KEY", "")
    if not api_key:
        sys.exit("DEEPINFRA_API_KEY not set")
    only = {x.strip() for x in args.only.split(",") if x.strip()}
    sys_prompt = tp.build_system_prompt()
    cache = load_cache_map(args.cache)
    lock = threading.Lock()
    t0 = time.monotonic()

    if args.scope == "school":
        concept_domains = ACTIVE_CONCEPT_DOMAINS
        courses = ACTIVE_COURSES
        destinations = ACTIVE_DESTINATIONS
    elif args.scope == "university":
        concept_domains = UNI_CONCEPT_DOMAINS
        courses = UNI_COURSES
        destinations = UNI_DESTINATIONS
    else:
        concept_domains = ACTIVE_CONCEPT_DOMAINS + UNI_CONCEPT_DOMAINS
        courses = ACTIVE_COURSES | UNI_COURSES
        destinations = ACTIVE_DESTINATIONS | UNI_DESTINATIONS

    if "concepts" in only:
        translate_concepts(concept_domains, args, api_key, sys_prompt, cache, lock)
    if "courses" in only:
        translate_catalog_file("data/courses.json", courses, True, args, api_key, sys_prompt, cache, lock)
    if "destinations" in only:
        translate_catalog_file("data/destinations.json", destinations, False, args, api_key, sys_prompt, cache, lock)
    print(f"DONE in {time.monotonic() - t0:.1f}s")


if __name__ == "__main__":
    main()
