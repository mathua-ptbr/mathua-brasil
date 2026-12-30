#!/usr/bin/env python3
"""Extract and translate user-facing Go string literals in internal/generator/* to pt-BR."""
import argparse
import collections
import concurrent.futures
import hashlib
import json
import os
import pathlib
import re
import subprocess
import sys
import threading

ROOT = pathlib.Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))
import qa_ptbr as qa  # noqa: E402
import translate_ptbr as tp  # noqa: E402

DEFAULT_MODEL = "deepseek-ai/DeepSeek-V4.1-Flash"
DEFAULT_CACHE = pathlib.Path.home() / ".config/mathua/ptbr_go_cache.jsonl"

PKG_GLOSSARY_SECTIONS = {
    "arithmetic": [1, 2, 5],
    "prealgebra": [1, 2, 6, 7, 8, 9],
    "algebra": [1, 2, 10],
    "geometry": [1, 2, 11],
    "trigonometry": [1, 2, 12],
    "precalculus": [1, 2, 13],
    "complex": [1, 2, 14],
    "linalg": [1, 2, 15],
    "discrete": [1, 2, 16],
    "combinatorics": [1, 2, 16, 18],
    "statistics": [1, 2, 17],
    "probability": [1, 2, 18],
    "calculus": [1, 2, 13, 19],
    "odes": [1, 2, 15, 19, 20],
    "realanalysis": [1, 2, 19, 21],
    "abstract": [1, 2, 22],
    "numtheory": [1, 2, 16, 23],
    "topology": [1, 2, 21, 24],
    "graphtheory": [1, 2, 16, 25],
    "numerical": [1, 2, 15, 19, 26],
    "optimization": [1, 2, 15, 19, 27],
    "machinelearning": [1, 2, 15, 17, 18, 28],
    "dsa": [1, 2, 16, 25, 29],
    "logic": [1, 2, 16, 30],
    "categorytheory": [1, 2, 22, 31],
    "algebraicgeometry": [1, 2, 22, 32],
    "functionalanalysis": [1, 2, 15, 21, 33],
    "differentialgeometry": [1, 2, 15, 19, 34],
    "classicalmechanics": [1, 2, 19, 20, 35],
    "electromagnetism": [1, 2, 19, 36],
    "thermostatmech": [1, 2, 18, 19, 37],
    "quantummechanics": [1, 2, 15, 19, 38],
    "gametheory": [1, 2, 18, 39],
    "informationtheory": [1, 2, 18, 40],
    "continuumfluids": [1, 2, 19, 20, 41],
    "financialmath": [1, 2, 18, 20, 42],
    "actuarialmath": [1, 2, 17, 18, 43],
    "mathbiology": [1, 2, 18, 20, 44],
    "signalcontrol": [1, 2, 14, 19, 20, 45],
    "operationsresearch": [1, 2, 18, 25, 27, 46],
    "mathematicalphysics": [1, 2, 14, 19, 20, 47],
}

CONCEPT_ID_RE = re.compile(r'^[a-z0-9_]+\.[a-z0-9_.]+$')
IMPERIAL_RE = re.compile(
    r'\b(?:feet|foot|inch|inches|yard|yards|mile|miles|ounce|ounces|pound|pounds|gallon|gallons|acre|acres|fahrenheit)\b',
    re.I,
)
WORD_RE = re.compile(r'[A-Za-z]{2,}')
# Strict Go fmt verbs when inside fmt.* calls, plus safe subset everywhere else
FMT_VERB_STRICT_RE = re.compile(r'%(?:\[\d+\])?[+#0\- ]*(?:\*|\d+)?(?:\.(?:\*|\d+))?[vTtbcdoOqxXUeEfFgGsp%]')
FMT_VERB_SAFE_RE = re.compile(r'%%|%(?:\[\d+\])?[+#0\-]*(?:\d+)?(?:\.\d+)?[dsfvgexX](?![A-Za-z])')
SKIP_LATEX_ONLY_RE = re.compile(r'\\(?:frac|dfrac|tfrac|sqrt|cdot|times|div|pm|mp|le|ge|leq|geq|ne|neq|approx|equiv|infty|pi|theta|alpha|beta|gamma|delta|epsilon|lambda|mu|sigma|omega|phi|psi|sin|cos|tan|cot|sec|csc|arcsin|arccos|arctan|sinh|cosh|tanh|log|ln|exp|lim|sum|prod|int|left|right|text|mathrm|mathbf|mathbb|mathcal|operatorname|overline|underline|vec|hat|bar|tilde|binom|choose|pmod|mod|quad|qquad|begin|end|matrix|bmatrix|pmatrix|vmatrix|cases|aligned|dots|cdots|ldots|vdots|ddots|subset|subseteq|supset|supseteq|in|notin|cup|cap|setminus|emptyset|forall|exists|neg|land|lor|implies|iff|to|mapsto|rightarrow|leftarrow|leftrightarrow|Rightarrow|Leftarrow|Leftrightarrow|angle|triangle|perp|parallel|cong|sim|circ|degree|prime|partial|nabla|det|dim|ker|rank|tr|gcd|lcm|min|max|sup|inf|arg|Re|Im|deg|rad)\b')

SKIP_FIELD_NAMES = {
    "ConceptID", "ID", "PrereqConcept", "Prereq", "Slug", "Kind", "Type",
    "AnswerType", "Format", "Key", "Tag", "Op", "Symbol", "Category",
}


def sha256_str(s):
    return hashlib.sha256(s.encode("utf-8")).hexdigest()


def load_cache(path):
    p = pathlib.Path(path)
    out = {}
    if not p.exists():
        return out
    for line in p.read_text(encoding="utf-8").splitlines():
        if line.strip():
            row = json.loads(line)
            out[row["key"]] = row["value"]
    return out


def append_cache(path, lock, key, value):
    p = pathlib.Path(path)
    p.parent.mkdir(parents=True, exist_ok=True)
    with lock:
        with p.open("a", encoding="utf-8") as fh:
            fh.write(json.dumps({"key": key, "value": value}, ensure_ascii=False) + "\n")


def scan_go_strings(src):
    """Lex Go source and return list of dicts for all interpreted and raw string literals."""
    n = len(src)
    i = 0
    tokens = []
    line = 1
    while i < n:
        c = src[i]
        if c == "\n":
            line += 1
            i += 1
        elif c == "/" and i + 1 < n and src[i + 1] == "/":
            i += 2
            while i < n and src[i] != "\n":
                i += 1
        elif c == "/" and i + 1 < n and src[i + 1] == "*":
            i += 2
            while i + 1 < n and not (src[i] == "*" and src[i + 1] == "/"):
                if src[i] == "\n":
                    line += 1
                i += 1
            i += 2
        elif c == "'":
            i += 1
            while i < n:
                if src[i] == "\\":
                    i += 2
                    continue
                if src[i] == "'":
                    i += 1
                    break
                if src[i] == "\n":
                    line += 1
                i += 1
        elif c == "`":
            start = i
            start_line = line
            i += 1
            while i < n and src[i] != "`":
                if src[i] == "\n":
                    line += 1
                i += 1
            end = min(i + 1, n)
            tokens.append({"start": start, "end": end, "line": start_line, "quote": "`", "raw": src[start:end]})
            i = end
        elif c == '"':
            start = i
            start_line = line
            i += 1
            while i < n:
                if src[i] == "\\":
                    i += 2
                    continue
                if src[i] == '"':
                    i += 1
                    break
                if src[i] == "\n":
                    line += 1
                i += 1
            tokens.append({"start": start, "end": i, "line": start_line, "quote": '"', "raw": src[start:i]})
        else:
            i += 1
    return tokens


_ESC_MAP = {"n": "\n", "t": "\t", "r": "\r", "\\": "\\", '"': '"', "a": "\a", "b": "\b", "f": "\f", "v": "\v"}


def decode_go_string(tok):
    raw = tok["raw"]
    if tok["quote"] == "`":
        return raw[1:-1]
    s = raw[1:-1]
    out = []
    i = 0
    while i < len(s):
        if s[i] == "\\" and i + 1 < len(s):
            nxt = s[i + 1]
            if nxt in _ESC_MAP:
                out.append(_ESC_MAP[nxt])
                i += 2
            elif nxt == "x" and i + 3 < len(s):
                out.append(chr(int(s[i + 2:i + 4], 16)))
                i += 4
            elif nxt == "u" and i + 5 < len(s):
                out.append(chr(int(s[i + 2:i + 6], 16)))
                i += 6
            elif nxt == "U" and i + 9 < len(s):
                out.append(chr(int(s[i + 2:i + 10], 16)))
                i += 10
            else:
                out.append(s[i:i + 2])
                i += 2
        else:
            out.append(s[i])
            i += 1
    return "".join(out)


def encode_go_string(val, quote):
    if quote == "`" and "`" not in val:
        return "`" + val + "`"
    out = (
        val.replace("\\", "\\\\")
           .replace('"', '\\"')
           .replace("\r", "\\r")
           .replace("\n", "\\n")
           .replace("\t", "\\t")
    )
    return '"' + out + '"'


def find_import_lines(src):
    lines = src.splitlines()
    imp = set()
    in_block = False
    for idx, ln in enumerate(lines, 1):
        st = ln.strip()
        if st.startswith("import ("):
            in_block = True
            imp.add(idx)
        elif in_block:
            imp.add(idx)
            if st == ")":
                in_block = False
        elif st.startswith("import "):
            imp.add(idx)
    return imp


def find_struct_tag_lines(src):
    tags = set()
    for idx, ln in enumerate(src.splitlines(), 1):
        if re.search(r'`\s*(?:json|yaml|toml|db|xml):"[^"]*"', ln):
            tags.add(idx)
    return tags


def is_inside_facts_block(src, pos):
    # Walk backward modestly looking for Facts: map[...]{ or Facts[...]=
    window = src[max(0, pos - 600):pos]
    m_all = list(re.finditer(r'(?:\bFacts\s*:\s*map\[[^\]]+\][^{]+\{|\bfacts\s*:?=\s*map\[[^\]]+\][^{]+\{)', window))
    if not m_all:
        return False
    tail = window[m_all[-1].end():]
    depth = 1
    for ch in tail:
        if ch == "{":
            depth += 1
        elif ch == "}":
            depth -= 1
            if depth == 0:
                return False
    return True


def prev_non_ws(src, pos):
    i = pos - 1
    while i >= 0 and src[i] in " \t\r\n":
        i -= 1
    return i


def next_non_ws(src, pos):
    i = pos
    while i < len(src) and src[i] in " \t\r\n":
        i += 1
    return i


def prev_ident(src, pos):
    j = prev_non_ws(src, pos)
    if j < 0 or src[j] not in (":", "=", "(", ",", "+"):
        return ""
    op_end = j
    while op_end >= 0 and src[op_end] in ":=(,+ \t\r\n":
        op_end -= 1
    m = re.search(r'([A-Za-z_][A-Za-z0-9_]*)$', src[max(0, op_end - 40):op_end + 1])
    return m.group(1) if m else ""


def is_fmt_call_arg(src, pos):
    win = src[max(0, pos - 160):pos]
    m = list(re.finditer(r'\b(?:fmt\.(?:Sprintf|Fprintf|Errorf)|Sprintf|Fprintf)\s*\(', win))
    if not m:
        return False
    tail = win[m[-1].end():]
    depth = 1
    in_str = None
    i = 0
    while i < len(tail):
        c = tail[i]
        if in_str:
            if in_str == '"' and c == "\\":
                i += 2
                continue
            if c == in_str:
                in_str = None
        else:
            if c in ('"', "`"):
                in_str = c
            elif c == "(":
                depth += 1
            elif c == ")":
                depth -= 1
                if depth == 0:
                    return False
        i += 1
    return True


def has_english_words(val):
    # Strip fmt verbs and common LaTeX commands before testing for English letters
    cleaned = FMT_VERB_SAFE_RE.sub(" ", val)
    cleaned = SKIP_LATEX_ONLY_RE.sub(" ", cleaned)
    cleaned = re.sub(r'\\[a-zA-Z]+', " ", cleaned)
    # Remove single-letter math variable patterns like "f(x)"
    words = [w for w in WORD_RE.findall(cleaned) if w.lower() not in {"dx", "dy", "dz", "dt", "du", "dv", "ln", "lg", "cm", "mm", "km", "kg", "mg", "ml", "ms", "hz", "eq", "id"}]
    return len(words) > 0


def classify_token(src, tok, imp_lines, tag_lines):
    line = tok["line"]
    val = decode_go_string(tok)
    if not val.strip():
        return "skip_empty", val
    if line in imp_lines:
        return "skip_import", val
    if line in tag_lines and tok["quote"] == "`":
        return "skip_tag", val
    if CONCEPT_ID_RE.match(val.strip()):
        return "skip_id", val

    # Check immediate line context
    line_start = src.rfind("\n", 0, tok["start"]) + 1
    line_end = src.find("\n", tok["end"])
    if line_end == -1:
        line_end = len(src)
    line_text = src[line_start:line_end]

    # Skip map/index lookups m["foo"] and equality checks == "foo" / != "foo"
    p_idx = prev_non_ws(src, tok["start"])
    n_idx = next_non_ws(src, tok["end"])
    p_ch = src[p_idx] if p_idx >= 0 else ""
    n_ch = src[n_idx] if n_idx < len(src) else ""
    if p_ch == "[" and n_ch == "]":
        return "skip_index", val
    if p_idx >= 1 and src[p_idx - 1:p_idx + 1] in ("==", "!="):
        return "skip_cmp", val
    if n_idx + 1 < len(src) and src[n_idx:n_idx + 2] in ("==", "!="):
        return "skip_cmp", val
    # Skip map literal keys ("key": value)
    if n_ch == ":" and (n_idx + 1 >= len(src) or src[n_idx + 1] != "="):
        return "skip_key", val
    # Skip case labels ("foo":)
    if re.match(r'\s*case\b', line_text) and n_ch in (":", ","):
        return "skip_case", val
    # Skip reg.Register("id", ...)
    if "Register(" in line_text[:max(0, tok["start"] - line_start)]:
        return "skip_register", val
    # Skip log/panic/t.Fatal/error checks in non-user code? Keep errors flagged only
    if re.search(r'\b(?:panic|log\.(?:Print|Fatal))\s*\(', line_text):
        return "skip_log", val
    # Skip facts assignments / block entries
    if is_inside_facts_block(src, tok["start"]) or re.search(r'\bfacts\s*\[', line_text, re.I):
        if has_english_words(val):
            return "flag_facts", val
        return "skip_facts", val

    # Check struct field identifier before string
    ident = prev_ident(src, tok["start"])
    if ident in SKIP_FIELD_NAMES:
        return "skip_field", val
    if ident == "Answer" and re.match(r'^\s*[A-Za-z][A-Za-z0-9 /\-]*\s*$', val):
        # Single/word answers like "yes", "no", "linear" require paired grading check
        if re.search(r'[A-Za-z]{2,}', val):
            return "flag_answer", val
    if ident in ("DisplayAnswer", "Unit") and has_english_words(val):
        return "flag_answer", val

    if not has_english_words(val):
        return "skip_no_english", val

    # Skip code-like identifiers (no spaces, snake_case or camelCase short tokens unless in prose field)
    prose_field = ident in ("Question", "Explanation", "Hint", "Prompt", "Message", "Feedback", "Title", "Label", "Text", "Description", "Stem", "Reason")
    if not prose_field and " " not in val.strip():
        if re.match(r'^[a-z0-9_]+$', val.strip()) or re.match(r'^[A-Z][a-zA-Z0-9_]+$', val.strip()):
            # Standalone capitalized/lowercase words inside slices (like choice labels or noun pools)
            if not re.search(r'\b(?:yes|no|true|false|and|or|not|the|is|are|none|undefined|infinity|even|odd|linear|positive|negative|zero|north|south|east|west|left|right|up|down|red|blue|green|yellow|black|white|heads|tails)\b', val.strip(), re.I):
                return "skip_ident", val

    if IMPERIAL_RE.search(val):
        return "translate_imperial", val
    return "translate", val


def load_glossary_excerpt(pkg):
    gp = ROOT / "GLOSSARY_PT_BR.md"
    if not gp.exists():
        return ""
    want = set(PKG_GLOSSARY_SECTIONS.get(pkg, [1, 2]))
    chunks = []
    cur_sec = None
    buf = []
    for ln in gp.read_text(encoding="utf-8").splitlines():
        m = re.match(r'^##\s+(\d+)\.', ln)
        if m:
            if cur_sec in want and buf:
                chunks.append("\n".join(buf))
            cur_sec = int(m.group(1))
            buf = [ln]
        elif cur_sec is not None:
            buf.append(ln)
    if cur_sec in want and buf:
        chunks.append("\n".join(buf))
    return "\n\n".join(chunks)[:7000]


def build_sys_prompt(pkg):
    gl = load_glossary_excerpt(pkg)
    return (
        "You translate UI/math problem strings from Go source code (Mathua) from English to natural Brazilian Portuguese (pt-BR).\n"
        "You receive a JSON object mapping string IDs to English text strings. Return ONLY a JSON object with the exact same keys and translated pt-BR string values.\n"
        "STRICT RULES:\n"
        "1. Preserve ALL Go format verbs EXACTLY as-is (%d, %s, %.2f, %+d, %v, %%, etc.) in exact count and order.\n"
        "2. Preserve ALL LaTeX commands, math expressions, variable names, and delimiters ($...$, \\(...\\), \\[...\\]) untouched — only translate natural-language words (including words inside \\text{...}).\n"
        "3. Preserve leading/trailing whitespace and newlines (\\n, \\t) EXACTLY as in the input string.\n"
        "4. Do NOT convert US decimal dots or thousands commas in numeric literals (like 3.14, 1,000) — the HTTP boundary formatter handles that automatically.\n"
        "5. Replace (yes/no) with (sim/não) and (true/false) with (verdadeiro/falso).\n"
        "6. Do NOT invent emojis. Keep tone clear, concise, and natural for Brazilian Ensino Fundamental / Médio / ENEM / Superior students.\n"
        "7. For standalone math terms or word-problem nouns (e.g. 'apples', 'red', 'heads', 'tails'), translate naturally (e.g. 'maçãs', 'vermelho', 'cara', 'coroa').\n"
        "8. Follow the terminology glossary below strictly.\n\n"
        f"GLOSSARY EXCERPT ({pkg}):\n{gl}\n"
    )


def verb_multiset(s, is_fmt):
    rx = FMT_VERB_STRICT_RE if is_fmt else FMT_VERB_SAFE_RE
    return collections.Counter(rx.findall(s))


def validate_batch(content, items_by_key):
    errs = []
    try:
        parsed = json.loads(content)
    except Exception as exc:
        return None, [f"invalid JSON: {exc}"]
    if not isinstance(parsed, dict):
        return None, ["response is not a JSON object"]
    exp_keys = set(items_by_key.keys())
    got_keys = set(parsed.keys())
    if exp_keys != got_keys:
        errs.append(f"key mismatch: missing={sorted(exp_keys - got_keys)[:5]} extra={sorted(got_keys - exp_keys)[:5]}")
        return None, errs
    cleaned = {}
    for k, meta in items_by_key.items():
        v = parsed[k]
        if not isinstance(v, str):
            errs.append(f"key {k}: value is not string")
            continue
        orig = meta["val"]
        # Check format verbs
        if verb_multiset(orig, meta["is_fmt"]) != verb_multiset(v, meta["is_fmt"]):
            errs.append(f"key {k}: fmt verb mismatch orig={orig!r} got={v!r}")
        # Check leading/trailing newline count
        if (len(orig) - len(orig.lstrip("\n"))) != (len(v) - len(v.lstrip("\n"))):
            errs.append(f"key {k}: leading newline mismatch orig={orig!r} got={v!r}")
        if (len(orig) - len(orig.rstrip("\n"))) != (len(v) - len(v.rstrip("\n"))):
            errs.append(f"key {k}: trailing newline mismatch orig={orig!r} got={v!r}")
        # Check emoji via qa_ptbr
        tmp_errs, tmp_warns = [], []
        qa.check_text_hygiene(v, f"key:{k}", tmp_errs, tmp_warns)
        for e in tmp_errs:
            if "emoji" in e.lower():
                errs.append(e)
        # Keep leading/trailing single space parity for concatenated fragments
        if orig.startswith(" ") and not v.startswith(" "):
            v = " " + v
        if orig.endswith(" ") and not v.endswith(" "):
            v = v + " "
        cleaned[k] = v
    return (cleaned if not errs else None), errs


def translate_batch(api_key, model, sys_prompt, batch_items, cache, cache_path, lock, force=False, retries=2):
    # Deduplicate by (val, is_fmt) using cache key so identical strings across files are translated once
    out = {}
    todo = {}
    stats_tot = {"prompt_tokens": 0, "completion_tokens": 0, "elapsed_s": 0.0, "cached": 0}
    for idx, meta in enumerate(batch_items):
        ck = sha256_str(json.dumps({"m": model, "s": sys_prompt, "v": meta["val"], "f": meta["is_fmt"]}, ensure_ascii=False))
        if not force and ck in cache:
            out[idx] = cache[ck]
            stats_tot["cached"] += 1
        else:
            todo[str(idx)] = {"val": meta["val"], "is_fmt": meta["is_fmt"], "ck": ck}
    if not todo:
        return out, stats_tot, []

    user_payload = {k: d["val"] for k, d in todo.items()}
    messages = [
        {"role": "system", "content": sys_prompt},
        {"role": "user", "content": json.dumps(user_payload, ensure_ascii=False)},
    ]
    last_errs = []
    for _ in range(retries + 1):
        content, st = tp.call_deepinfra(api_key, model, messages, json_mode=True, temperature=0.0)
        stats_tot["prompt_tokens"] += st["prompt_tokens"]
        stats_tot["completion_tokens"] += st["completion_tokens"]
        stats_tot["elapsed_s"] += st["elapsed_s"]
        parsed, errs = validate_batch(content, todo)
        last_errs = errs
        if parsed is not None:
            for k, val in parsed.items():
                out[int(k)] = val
                append_cache(cache_path, lock, todo[k]["ck"], val)
                cache[todo[k]["ck"]] = val
            return out, stats_tot, []
        messages.append({"role": "assistant", "content": content})
        messages.append({"role": "user", "content": "Fix these validation errors and return ONLY the corrected JSON object:\n" + "\n".join(errs[:10])})
    return out, stats_tot, last_errs


def collect_file_tokens(path):
    src = path.read_text(encoding="utf-8")
    imp_lines = find_import_lines(src)
    tag_lines = find_struct_tag_lines(src)
    tokens = scan_go_strings(src)
    counts = collections.Counter()
    items = []
    flagged_facts = []
    flagged_answers = []
    flagged_imperial = []
    for tok in tokens:
        cls, val = classify_token(src, tok, imp_lines, tag_lines)
        counts[cls] += 1
        if cls in ("translate", "translate_imperial"):
            is_fmt = is_fmt_call_arg(src, tok["start"])
            items.append({"tok": tok, "val": val, "is_fmt": is_fmt, "cls": cls})
            if cls == "translate_imperial":
                flagged_imperial.append((tok["line"], val[:90]))
        elif cls == "flag_facts":
            flagged_facts.append((tok["line"], val[:90]))
        elif cls == "flag_answer":
            flagged_answers.append((tok["line"], val[:90]))
    return src, counts, items, flagged_facts, flagged_answers, flagged_imperial


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--pkg", required=True, help="Package dir name under internal/generator/")
    ap.add_argument("--files", nargs="*", default=[], help="Optional subset of filenames in pkg")
    ap.add_argument("--model", default=DEFAULT_MODEL)
    ap.add_argument("--cache", default=str(DEFAULT_CACHE))
    ap.add_argument("--batch-size", type=int, default=35)
    ap.add_argument("--workers", type=int, default=4)
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--apply", action="store_true")
    ap.add_argument("--force", action="store_true")
    args = ap.parse_args()

    if not args.dry_run and not args.apply:
        ap.error("Pass --dry-run or --apply")

    pkg_dir = ROOT / "internal/generator" / args.pkg
    srcs = sorted(p for p in pkg_dir.glob("*.go") if not p.name.endswith("_test.go"))
    if args.files:
        wanted = set(args.files)
        srcs = [p for p in srcs if p.name in wanted]

    file_data = {}
    tot_translate = tot_facts = tot_ans = tot_imp = 0
    for p in srcs:
        src, counts, items, ff, fa, fi = collect_file_tokens(p)
        file_data[p] = (src, items, ff, fa, fi)
        tot_translate += len(items)
        tot_facts += len(ff)
        tot_ans += len(fa)
        tot_imp += len(fi)
        print(f"  {p.name:28s} translate={len(items):4d}  flag_facts={len(ff):3d}  flag_ans={len(fa):3d}  imperial={len(fi):2d}")

    print(f"TOTAL ({args.pkg}): translate={tot_translate}  flag_facts={tot_facts}  flag_ans={tot_ans}  imperial={tot_imp}")

    if args.dry_run:
        print("\n--- Sample translate items (first 15) ---")
        shown = 0
        for p, (_, items, _, _, _) in file_data.items():
            for it in items:
                print(f"  {p.name}:{it['tok']['line']}: {'[fmt] ' if it['is_fmt'] else ''}{it['val'][:95]!r}")
                shown += 1
                if shown >= 15:
                    break
            if shown >= 15:
                break
        if tot_facts:
            print("\n--- Flagged Facts strings (first 15) ---")
            shown = 0
            for p, (_, _, ff, _, _) in file_data.items():
                for ln, v in ff:
                    print(f"  {p.name}:{ln}: {v!r}")
                    shown += 1
                    if shown >= 15:
                        break
                if shown >= 15:
                    break
        if tot_ans:
            print("\n--- Flagged Answer strings (first 15) ---")
            shown = 0
            for p, (_, _, _, fa, _) in file_data.items():
                for ln, v in fa:
                    print(f"  {p.name}:{ln}: {v!r}")
                    shown += 1
                    if shown >= 15:
                        break
                if shown >= 15:
                    break
        if tot_imp:
            print("\n--- Imperial unit hits (first 20) ---")
            shown = 0
            for p, (_, _, _, _, fi) in file_data.items():
                for ln, v in fi:
                    print(f"  {p.name}:{ln}: {v!r}")
                    shown += 1
                    if shown >= 20:
                        break
                if shown >= 20:
                    break
        return

    api_key = os.environ.get("DEEPINFRA_API_KEY", "").strip()
    if not api_key:
        sys.exit("DEEPINFRA_API_KEY not set. Load ~/.config/mathua/deepinfra.env first.")

    sys_prompt = build_sys_prompt(args.pkg)
    cache = load_cache(args.cache)
    lock = threading.Lock()

    # Build deduplicated unique worklist across all files
    uniq = {}
    for p, (_, items, _, _, _) in file_data.items():
        for it in items:
            key = (it["val"], it["is_fmt"])
            if key not in uniq:
                uniq[key] = {"val": it["val"], "is_fmt": it["is_fmt"]}
    uniq_keys = list(uniq.keys())
    batches = [uniq_keys[i:i + args.batch_size] for i in range(0, len(uniq_keys), args.batch_size)]
    print(f"Unique strings: {len(uniq_keys)} -> {len(batches)} batches (size {args.batch_size}, workers {args.workers})")

    translated_map = {}
    tot_in = tot_out = tot_cached = 0
    tot_errs = []

    def run_batch(bkeys):
        bitems = [uniq[k] for k in bkeys]
        res, st, errs = translate_batch(api_key, args.model, sys_prompt, bitems, cache, args.cache, lock, force=args.force)
        return bkeys, res, st, errs

    with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as ex:
        futs = [ex.submit(run_batch, b) for b in batches]
        for idx, fut in enumerate(concurrent.futures.as_completed(futs), 1):
            bkeys, res, st, errs = fut.result()
            tot_in += st["prompt_tokens"]
            tot_out += st["completion_tokens"]
            tot_cached += st["cached"]
            for i, k in enumerate(bkeys):
                if i in res:
                    translated_map[k] = res[i]
            if errs:
                tot_errs.extend(errs)
            print(f"  batch {idx}/{len(batches)} done (cached={st['cached']} in={st['prompt_tokens']} out={st['completion_tokens']} errs={len(errs)})")

    if tot_errs:
        print(f"WARNING: {len(tot_errs)} validation error(s) — untranslated strings kept in English:")
        for e in tot_errs[:10]:
            print("  ERR:", e)

    modified = []
    for p, (src, items, _, _, _) in file_data.items():
        reps = []
        for it in items:
            key = (it["val"], it["is_fmt"])
            if key in translated_map and translated_map[key] != it["val"]:
                tok = it["tok"]
                reps.append((tok["start"], tok["end"], encode_go_string(translated_map[key], tok["quote"])))
        if not reps:
            continue
        reps.sort(key=lambda x: x[0], reverse=True)
        out_src = src
        for s, e, repl in reps:
            out_src = out_src[:s] + repl + out_src[e:]
        p.write_text(out_src, encoding="utf-8")
        modified.append(str(p))

    if modified:
        subprocess.run(["gofmt", "-w"] + modified, check=True)
    print(f"Done: modified={len(modified)} files, cached={tot_cached}, prompt_tokens={tot_in}, completion_tokens={tot_out}")


if __name__ == "__main__":
    main()
