#!/usr/bin/env python3
"""Translate web/next-app/data/glossary/*.json to pt-BR using DeepInfra."""
import argparse
import concurrent.futures
import copy
import hashlib
import json
import os
import pathlib
import re
import sys
import threading
import time

ROOT = pathlib.Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))
import qa_ptbr as qa  # noqa: E402
import translate_ptbr as tp  # noqa: E402

GLOSSARY_DIR = ROOT / "web" / "next-app" / "data" / "glossary"
READING_PREFIX_RE = re.compile(r"^\s*(read|lê-se|le-se|leia)\b", re.I)

LICENSE_PTBR = {
    "CC BY-SA (site footer); consulted, original wording":
        "CC BY-SA (rodapé do site); consultado, redação original",
    "NIST DLMF; see site for citing guidance; consulted, original wording":
        "NIST DLMF; ver orientações de citação no site; consultado, redação original",
    "CC BY-NC-SA 4.0 (openstax.org footer); consulted as reference, original wording, no text reused":
        "CC BY-NC-SA 4.0 (rodapé openstax.org); consultado como referência, redação original, sem reutilização de texto",
    "Unicode License Agreement; glyph identity":
        "Unicode License Agreement; identidade do glifo",
    "NIST DADS (U.S. federal reference); consulted, original wording":
        "NIST DADS (referência federal dos EUA); consultado, redação original",
    "Public Domain (page footer); consulted, original wording":
        "Domínio Público (rodapé da página); consultado, redação original",
    "© University of St Andrews (MacTutor); consulted as reference, original wording, no text reused":
        "© University of St Andrews (MacTutor); consultado como referência, redação original, sem reutilização de texto",
    "CC BY-NC-SA 3.0 (page footer); consulted as reference, original wording, no text reused":
        "CC BY-NC-SA 3.0 (rodapé da página); consultado como referência, redação original, sem reutilização de texto",
    "SEP (open access); consulted as reference, original wording, no text reused":
        "SEP (acesso aberto); consultado como referência, redação original, sem reutilização de texto",
    "CC BY-SA (PlanetMath); consulted, original wording, no text reused":
        "CC BY-SA (PlanetMath); consultado, redação original, sem reutilização de texto",
    "Page license not declared; consulted as reference, original wording, no text reused":
        "Licença da página não declarada; consultado como referência, redação original, sem reutilização de texto",
    "CC BY-SA 4.0 (Wikipedia footer); consulted as reference, original wording, no text reused":
        "CC BY-SA 4.0 (rodapé da Wikipédia); consultado como referência, redação original, sem reutilização de texto",
    "© Wolfram Research (MathWorld); consulted as reference, original wording, no text reused":
        "© Wolfram Research (MathWorld); consultado como referência, redação original, sem reutilização de texto",
    "Author/university course notes; consulted as reference, original wording, no text reused":
        "Notas de aula de autor/universidade; consultado como referência, redação original, sem reutilização de texto",
    "CC BY-NC-SA 4.0 (page footer); consulted as reference, original wording, no text reused":
        "CC BY-NC-SA 4.0 (rodapé da página); consultado como referência, redação original, sem reutilização de texto",
    "© Encyclopaedia Britannica; consulted as reference, original wording, no text reused":
        "© Encyclopaedia Britannica; consultado como referência, redação original, sem reutilização de texto",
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


def has_tex_prose(tex):
    return "\\text" in tex or "\\mathrm" in tex


def localize_tex_decimals(tex, entry_id):
    if entry_id == "decimal-point":
        return tex
    out = re.sub(r"(\d)\.(\d)", r"\1{,}\2", tex)
    if entry_id == "discrete-distributions" and "Bin(10, 0{,}5)" in out:
        out = out.replace("Bin(10, 0{,}5)", "Bin(10; 0{,}5)")
    return out


def build_payload_entry(r):
    item = {
        "name": r["name"],
        "aliases": r["aliases"],
        "definition": r["definition"],
        "reading": r["reading"],
        "example_explanations": [ex["explanation"] for ex in r["examples"]],
    }
    if any(has_tex_prose(ex["tex"]) for ex in r["examples"]):
        item["example_tex"] = [ex["tex"] for ex in r["examples"]]
    if "pronunciation" in r:
        item["pronunciation"] = r["pronunciation"]
    if "contexts" in r:
        item["contexts"] = r["contexts"]
    if "commonMistakes" in r:
        item["commonMistakes"] = r["commonMistakes"]
    if "notes" in r:
        item["notes"] = r["notes"]
    return item


def validate_chunk(raw, expected_spec, rel_label):
    errs, warns = [], []
    try:
        obj = json.loads(tp.strip_fences(raw))
    except json.JSONDecodeError as e:
        return None, [f"invalid JSON: {e}"], warns
    items = obj.get("items") if isinstance(obj, dict) else None
    if not isinstance(items, dict):
        return None, ['JSON must be {"items": {id: {...}}}'], warns
    if set(items.keys()) != set(expected_spec.keys()):
        missing = sorted(set(expected_spec) - set(items))[:5]
        extra = sorted(set(items) - set(expected_spec))[:5]
        return None, [f"IDs mismatch missing={missing} extra={extra}"], warns

    for eid, spec in expected_spec.items():
        v = items[eid]
        if not isinstance(v, dict):
            errs.append(f"{eid}: entry must be object")
            continue
        if set(v.keys()) != set(spec.keys()):
            errs.append(f"{eid}: keys {sorted(v.keys())} != {sorted(spec.keys())}")
            continue

        for fld in ("name", "definition", "reading", "pronunciation", "notes"):
            if fld not in spec:
                continue
            s = v[fld]
            if not isinstance(s, str) or not s.strip():
                errs.append(f"{eid}.{fld}: empty or non-string")
                continue
            if fld == "definition" and len(s.strip()) <= 20:
                errs.append(f"{eid}.definition: length <= 20")
            if fld == "reading" and READING_PREFIX_RE.match(s):
                errs.append(f"{eid}.reading: must not start with Read/Lê-se/Leia ({s!r})")
            qa.check_katex(s, f"{rel_label}:{eid}.{fld}", errs)
            qa.check_text_hygiene(s, f"{rel_label}:{eid}.{fld}", errs, warns)

        for fld in ("aliases", "example_explanations", "commonMistakes"):
            if fld not in spec:
                continue
            arr = v[fld]
            if not isinstance(arr, list) or (fld != "aliases" and len(arr) != len(spec[fld])) or (fld == "aliases" and len(arr) == 0):
                errs.append(f"{eid}.{fld}: invalid list length")
                continue
            for idx, s in enumerate(arr):
                if not isinstance(s, str) or not s.strip():
                    errs.append(f"{eid}.{fld}[{idx}]: empty or non-string")
                else:
                    qa.check_katex(s, f"{rel_label}:{eid}.{fld}[{idx}]", errs)
                    qa.check_text_hygiene(s, f"{rel_label}:{eid}.{fld}[{idx}]", errs, warns)

        if "example_tex" in spec:
            arr = v["example_tex"]
            if not isinstance(arr, list) or len(arr) != len(spec["example_tex"]):
                errs.append(f"{eid}.example_tex: invalid list length")
            else:
                for idx, tex in enumerate(arr):
                    if not isinstance(tex, str) or not tex.strip():
                        errs.append(f"{eid}.example_tex[{idx}]: empty")
                    elif tex.count("{") != tex.count("}"):
                        errs.append(f"{eid}.example_tex[{idx}]: unbalanced braces")
                    else:
                        qa.check_katex(f"${tex}$", f"{rel_label}:{eid}.example_tex[{idx}]", errs)

        if "contexts" in spec:
            arr = v["contexts"]
            if not isinstance(arr, list) or len(arr) != len(spec["contexts"]):
                errs.append(f"{eid}.contexts: invalid list length")
            else:
                for idx, c in enumerate(arr):
                    if not isinstance(c, dict) or set(c.keys()) != {"context", "meaning"}:
                        errs.append(f"{eid}.contexts[{idx}]: must have keys context, meaning")
                        continue
                    for cf in ("context", "meaning"):
                        s = c[cf]
                        if not isinstance(s, str) or not s.strip():
                            errs.append(f"{eid}.contexts[{idx}].{cf}: empty")
                        else:
                            qa.check_katex(s, f"{rel_label}:{eid}.contexts[{idx}].{cf}", errs)
                            qa.check_text_hygiene(s, f"{rel_label}:{eid}.contexts[{idx}].{cf}", errs, warns)

    return (items if not errs else None), errs, warns


def translate_chunk(api_key, model, sys_prompt, chunk, rel_label, cache, cache_path, lock, force=False, qa_retries=2):
    src = {r["id"]: build_payload_entry(r) for r in chunk}
    hints = {r["id"]: r["symbol"] for r in chunk}
    user_prompt = (
        "Traduza para português brasileiro (pt-BR) os verbetes do glossário matemático abaixo.\n"
        "Regras obrigatórias:\n"
        "1. Mantenha exatamente os mesmos IDs e exatamente as mesmas chaves em cada objeto.\n"
        "2. Use terminologia matemática padrão do Brasil (conforme GLOSSARY_PT_BR.md).\n"
        "3. No campo 'reading', NUNCA comece com 'Lê-se', 'Leia' ou 'Read' — forneça apenas a leitura direta entre aspas (ex.: \"“alfa”.\", \"“mais”.\", \"“f de x”.\").\n"
        "4. No campo 'aliases', forneça termos de busca naturais em pt-BR (com e sem sinônimos úteis).\n"
        "5. Se houver 'pronunciation', adapte a guia fonética para falantes de pt-BR.\n"
        "6. Se houver 'example_tex', traduza APENAS as palavras em inglês dentro de \\text{...} (ou \\mathrm{...}), mantendo os comandos LaTeX e usando {,} para decimais em fórmulas.\n"
        "7. Para o verbete 'decimal-point', traduza o nome como 'Ponto decimal (separador decimal)' e explique que no Brasil se usa a vírgula (2,5), enquanto o ponto (2.5) é usado em inglês, programação e calculadoras.\n"
        "8. Nunca use emojis.\n"
        "Responda APENAS com JSON no formato {\"items\": {\"<id>\": {...}}}.\n\n"
        f"Símbolos de referência (apenas leitura): {json.dumps(hints, ensure_ascii=False)}\n\n"
        + json.dumps({"items": src}, ensure_ascii=False, indent=2)
    )
    cache_key = sha256_str(json.dumps({"model": model, "sys": sys_prompt, "user": user_prompt}, ensure_ascii=False))
    if not force and cache_key in cache:
        return cache[cache_key], {"prompt_tokens": 0, "completion_tokens": 0, "cached": True}, []

    messages = [
        {"role": "system", "content": sys_prompt},
        {"role": "user", "content": user_prompt},
    ]
    tot_in = tot_out = 0
    last_errs, last_warns = [], []
    for _ in range(qa_retries + 1):
        content, stats = tp.call_deepinfra(api_key, model, messages, json_mode=True, temperature=0.0)
        tot_in += stats["prompt_tokens"]
        tot_out += stats["completion_tokens"]
        parsed, errs, warns = validate_chunk(content, src, rel_label)
        last_errs, last_warns = errs, warns
        if parsed is not None and not errs:
            append_cache_row(cache_path, lock, cache_key, parsed)
            return parsed, {"prompt_tokens": tot_in, "completion_tokens": tot_out, "cached": False}, warns
        messages.append({"role": "assistant", "content": content})
        messages.append({
            "role": "user",
            "content": "Corrija os erros abaixo e devolva APENAS o objeto JSON válido:\n- " + "\n- ".join(errs),
        })
    raise RuntimeError(f"{rel_label}: QA failed: {last_errs}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--model", default="deepseek-ai/DeepSeek-V4.1-Flash")
    ap.add_argument("--only", default="")
    ap.add_argument("--chunk-size", type=int, default=15)
    ap.add_argument("--workers", type=int, default=4)
    ap.add_argument("--force", action="store_true")
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--cache", default=os.path.expanduser("~/.config/mathua/ptbr_glossary_cache.jsonl"))
    args = ap.parse_args()

    api_key = os.environ.get("DEEPINFRA_API_KEY", "")
    if not api_key:
        sys.exit("DEEPINFRA_API_KEY not set")

    only = {x.strip().removesuffix(".json") for x in args.only.split(",") if x.strip()}
    files = sorted(GLOSSARY_DIR.glob("*.json"))
    if only:
        files = [f for f in files if f.stem in only]

    sys_prompt = tp.build_system_prompt()
    cache = load_cache_map(args.cache)
    lock = threading.Lock()
    t0 = time.monotonic()

    tasks = []
    file_data = {}
    for f in files:
        rows = json.loads(f.read_text(encoding="utf-8"))
        file_data[f] = rows
        for i in range(0, len(rows), args.chunk_size):
            tasks.append((f, i, rows[i:i + args.chunk_size]))

    def work(task):
        f, offset, chunk = task
        res, st, warns = translate_chunk(
            api_key, args.model, sys_prompt, chunk, f"{f.name}[{offset}]",
            cache, args.cache, lock, force=args.force,
        )
        return f, res, st, warns

    merged = {f: {} for f in files}
    tot_in = tot_out = cached_n = warn_n = 0
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as ex:
        for f, res, st, warns in ex.map(work, tasks):
            merged[f].update(res)
            tot_in += st["prompt_tokens"]
            tot_out += st["completion_tokens"]
            if st["cached"]:
                cached_n += 1
            warn_n += len(warns)

    for f in files:
        out_rows = copy.deepcopy(file_data[f])
        for r in out_rows:
            tr = merged[f][r["id"]]
            r["name"] = tr["name"]
            r["aliases"] = tr["aliases"]
            r["definition"] = tr["definition"]
            r["reading"] = tr["reading"]
            if "pronunciation" in tr:
                r["pronunciation"] = tr["pronunciation"]
            if "contexts" in tr:
                r["contexts"] = tr["contexts"]
            if "commonMistakes" in tr:
                r["commonMistakes"] = tr["commonMistakes"]
            if "notes" in tr:
                r["notes"] = tr["notes"]
            for idx, ex in enumerate(r["examples"]):
                ex["explanation"] = tr["example_explanations"][idx]
                if "example_tex" in tr:
                    ex["tex"] = localize_tex_decimals(tr["example_tex"][idx], r["id"])
                else:
                    ex["tex"] = localize_tex_decimals(ex["tex"], r["id"])
            for s in r["sources"]:
                lic = s["license"]
                if lic not in LICENSE_PTBR:
                    raise KeyError(f"Unmapped license in {f.name}/{r['id']}: {lic!r}")
                s["license"] = LICENSE_PTBR[lic]
        if not args.dry_run:
            f.write_text(json.dumps(out_rows, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        print(f"  {f.name:18s}: {len(out_rows):3d} entries | sample=({out_rows[0]['id']}, {out_rows[0]['name']!r})")

    print(f"DONE in {time.monotonic() - t0:.1f}s | chunks={len(tasks)} cached={cached_n} in={tot_in} out={tot_out} warns={warn_n}")


if __name__ == "__main__":
    main()
