# Translate plain <text> and multi-<tspan> labels in active pt-BR lesson SVGs via DeepInfra (cached, XML-validated).
import argparse
import hashlib
import html
import json
import os
import re
import sys
import textwrap
import time
import urllib.error
import urllib.request
import xml.etree.ElementTree as ET
from pathlib import Path
from xml.sax.saxutils import escape as xml_escape

API_URL = "https://api.deepinfra.com/v1/openai/chat/completions"
DEFAULT_MODEL = "deepseek-ai/DeepSeek-V4.1-Flash"
DEFAULT_CACHE = Path.home() / ".config/mathua/ptbr_svg_cache.jsonl"
DIAG_ROOT = Path("web/next-app/public/diagrams")
THINK_RE = re.compile(r"<think>.*?</think>\s*", re.S)
TEXT_NODE_RE = re.compile(r"(<text\b[^>]*>)(.*?)(</text>)", re.S)
TSPAN_RE = re.compile(r"(<tspan\b[^>]*>)(.*?)(</tspan>)", re.S)
DECIMAL_RE = re.compile(r"(?<![A-Za-z0-9_])(\d+)\.(\d+)(?![A-Za-z0-9_])")
MATH_WORDS = {
    "sin", "cos", "tan", "cot", "sec", "csc", "log", "exp", "lim", "mod",
    "gcd", "lcm", "abs", "min", "max", "det", "dim", "ker", "var", "cov",
    "pdf", "cdf", "pmf", "deg", "rad", "inf", "sup", "arg", "sgn",
}
SKIP_ONLY_WORDS = {
    "deg", "rad", "min", "max", "sec", "abs", "det", "dim", "ker", "var",
    "cov", "pdf", "cdf", "pmf", "exp", "lim", "mod", "inf", "sup", "arg",
    "sgn", "log", "cos",
}
CORE_DOMAINS = {
    "arithmetic", "fractions", "prealgebra", "algebra",
    "geometry", "trigonometry", "complex_numbers", "precalculus",
    "discrete_math", "number_theory", "statistics", "probability_theory",
}

SYSTEM_PROMPT = (
    "You translate short SVG math diagram labels from English to Brazilian Portuguese (pt-BR). "
    "Keep translations concise (same length or shorter than the English so labels fit inside diagram boxes). "
    "Use standard Brazilian math conventions: "
    "adapt BODMAS/BIDMAS to PEMDAS (Parênteses, Expoentes, ×÷, +−); "
    "GCF -> MDC; LCM -> MMC; "
    "sin -> sen, arcsin -> arcsen, sinh -> senh, tan -> tg, arctan -> arctg, "
    "cot -> cotg, arccot -> arccotg, csc -> cossec; "
    "decimal comma (,) instead of decimal dot (.), thousands dot (.) instead of thousands comma (,), "
    "and semicolon (;) for lists/intervals like (1; 4), [-2; 2], [n; n+1). "
    "Preserve variables, numbers, units, and math symbols verbatim. Fix obvious English typos naturally (e.g. 'forn' -> 'from'). "
    "Do not add quotes, notes, or emojis. "
    "Return ONLY a JSON array of translated strings matching the exact input length and order."
)

SYSTEM_TSPAN_PROMPT = (
    "You translate multi-line SVG math diagram captions from English to Brazilian Portuguese (pt-BR). "
    "Each input item is an object {\"lines\": N, \"text\": \"...\"}. "
    "Translate the full caption naturally and concisely (similar total length or shorter), following Brazilian math conventions: "
    "sin -> sen, arcsin -> arcsen, sinh -> senh, tan -> tg, arctan -> arctg, cot -> cotg, arccot -> arccotg, csc -> cossec; "
    "GCF -> MDC, LCM -> MMC, BODMAS -> PEMDAS; "
    "decimal comma (,), thousands dot (.), semicolon (;) for intervals like [n; n+1). "
    "Fix obvious English typos naturally (e.g. 'forn' -> 'from'). No emojis. "
    "Split each translated caption into EXACTLY N balanced lines (array of N strings) so it fits the SVG tspan rows. "
    "Return ONLY a JSON array of arrays of strings, matching the input length and order."
)


def sha256_key(kind: str, model: str, text: str, n_lines: int = 1) -> str:
    return hashlib.sha256(f"{kind}|{n_lines}|{model}\n{text}".encode("utf-8")).hexdigest()


def load_cache(path: Path) -> dict[str, object]:
    cache: dict[str, object] = {}
    if not path.exists():
        return cache
    for line in path.read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if not line:
            continue
        row = json.loads(line)
        cache[row["key"]] = row["dst"]
    return cache


def append_cache(path: Path, key: str, model: str, src: str, dst: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("a", encoding="utf-8") as fh:
        fh.write(json.dumps({"key": key, "model": model, "src": src, "dst": dst}, ensure_ascii=False) + "\n")


def find_active_svgs() -> list[Path]:
    active_ids: set[str] = set()
    for p in sorted(Path("data/concepts").rglob("*.json")):
        raw = json.loads(p.read_text(encoding="utf-8"))
        items = raw if isinstance(raw, list) else raw.get("concepts", [])
        for c in items:
            if isinstance(c, dict) and c.get("domain") in CORE_DOMAINS and c.get("id"):
                active_ids.add(c["id"])
    refs: set[str] = set()
    eng = Path("internal/engine/engine.go").read_text(encoding="utf-8")
    for cid, rel in re.findall(r'"([^"]+)":\s*"/diagrams/([^"]+\.svg)"', eng):
        if cid in active_ids:
            refs.add(rel)
    return sorted(DIAG_ROOT / r for r in refs if (DIAG_ROOT / r).exists())


def classify_text(text: str) -> str:
    if not text:
        return "skip"
    words = re.findall(r"[A-Za-z]{3,}", text)
    if words:
        non_skip = [w for w in words if w.lower() not in SKIP_ONLY_WORDS]
        if non_skip:
            return "llm"
    if DECIMAL_RE.search(text):
        return "decimal"
    return "skip"


def convert_decimals(text: str) -> str:
    return DECIMAL_RE.sub(r"\1,\2", text)


def normalize_lines(text_or_lines: object, n_lines: int) -> list[str]:
    if isinstance(text_or_lines, list):
        lines = [str(x).strip() for x in text_or_lines]
        if len(lines) == n_lines:
            return lines
        joined = " ".join(x for x in lines if x)
    else:
        joined = str(text_or_lines).strip()
    if n_lines <= 1:
        return [joined]
    width = max(12, (len(joined) + n_lines - 1) // n_lines + 4)
    wrapped = textwrap.wrap(joined, width=width)
    while len(wrapped) > n_lines:
        wrapped[-2] = wrapped[-2] + " " + wrapped[-1]
        wrapped.pop()
    while len(wrapped) < n_lines:
        wrapped.append("")
    return wrapped


def call_deepinfra(system_prompt: str, user_obj: object, expected_len: int, model: str, api_key: str) -> list:
    payload = {
        "model": model,
        "temperature": 0,
        "max_tokens": 4096,
        "messages": [
            {"role": "system", "content": system_prompt},
            {"role": "user", "content": json.dumps(user_obj, ensure_ascii=False)},
        ],
    }
    req = urllib.request.Request(
        API_URL,
        data=json.dumps(payload).encode("utf-8"),
        headers={
            "Authorization": f"Bearer {api_key}",
            "Content-Type": "application/json",
        },
        method="POST",
    )
    last_err = None
    for attempt in range(3):
        try:
            with urllib.request.urlopen(req, timeout=120) as resp:
                data = json.loads(resp.read().decode("utf-8"))
            raw = THINK_RE.sub("", data["choices"][0]["message"]["content"]).strip()
            if raw.startswith("```"):
                raw = re.sub(r"^```[a-zA-Z]*\s*", "", raw)
                raw = re.sub(r"\s*```$", "", raw)
            parsed = json.loads(raw)
            if not isinstance(parsed, list) or len(parsed) != expected_len:
                raise ValueError(f"Expected list len {expected_len}, got {type(parsed).__name__}")
            return parsed
        except (urllib.error.URLError, urllib.error.HTTPError, json.JSONDecodeError, ValueError, KeyError) as exc:
            last_err = exc
            time.sleep(2 * (attempt + 1))
    raise RuntimeError(f"DeepInfra batch failed after 3 attempts: {last_err}")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--apply", action="store_true")
    ap.add_argument("--model", default=DEFAULT_MODEL)
    ap.add_argument("--cache", type=Path, default=DEFAULT_CACHE)
    ap.add_argument("--batch-size", type=int, default=25)
    ap.add_argument("--report", type=Path, default=Path("output_4c_applied.txt"))
    args = ap.parse_args()

    svgs = find_active_svgs()
    cache = load_cache(args.cache)

    plain_items: dict[str, str] = {}      # key -> src
    tspan_items: dict[str, tuple[int, str]] = {}  # key -> (n_lines, joined_src)

    for p in svgs:
        raw = p.read_text(encoding="utf-8")
        for m in TEXT_NODE_RE.finditer(raw):
            inner = m.group(2)
            if "<" not in inner:
                plain = html.unescape(inner).strip()
                if classify_text(plain) == "llm":
                    k = sha256_key("plain_v2", args.model, plain, 1)
                    plain_items[k] = plain
            else:
                spans = TSPAN_RE.findall(inner)
                if not spans:
                    continue
                # Skip complex mixed nested tags inside tspan
                if any("<" in sp[1] for sp in spans):
                    continue
                joined = " ".join(html.unescape(sp[1]).strip() for sp in spans).strip()
                if classify_text(joined) == "llm":
                    k = sha256_key("tspan_v2", args.model, joined, len(spans))
                    tspan_items[k] = (len(spans), joined)

    uncached_plain = [(k, s) for k, s in sorted(plain_items.items()) if k not in cache]
    uncached_tspan = [(k, n, s) for k, (n, s) in sorted(tspan_items.items()) if k not in cache]

    if not args.apply:
        print(f"DRY-RUN: {len(svgs)} SVGs | plain={len(plain_items)} ({len(uncached_plain)} uncached) | tspan={len(tspan_items)} ({len(uncached_tspan)} uncached)")
        return 0

    api_key = os.environ.get("DEEPINFRA_API_KEY", "").strip()
    if (uncached_plain or uncached_tspan) and not api_key:
        print("ERROR: DEEPINFRA_API_KEY is not set", file=sys.stderr)
        return 1

    # 1. Translate plain <text> nodes
    for i in range(0, len(uncached_plain), args.batch_size):
        chunk = uncached_plain[i : i + args.batch_size]
        translated = call_deepinfra(SYSTEM_PROMPT, [s for _, s in chunk], len(chunk), args.model, api_key)
        for (k, s), dst in zip(chunk, translated):
            dst_str = str(dst).strip()
            cache[k] = dst_str
            append_cache(args.cache, k, args.model, s, dst_str)
        print(f"Plain: {min(i + args.batch_size, len(uncached_plain))}/{len(uncached_plain)}")

    # 2. Translate multi-<tspan> captions
    ts_batch = 12
    for i in range(0, len(uncached_tspan), ts_batch):
        chunk = uncached_tspan[i : i + ts_batch]
        req_obj = [{"lines": n, "text": s} for _, n, s in chunk]
        translated = call_deepinfra(SYSTEM_TSPAN_PROMPT, req_obj, len(chunk), args.model, api_key)
        for (k, n, s), dst in zip(chunk, translated):
            dst_lines = normalize_lines(dst, n)
            cache[k] = dst_lines
            append_cache(args.cache, k, args.model, s, dst_lines)
        print(f"Tspan: {min(i + ts_batch, len(uncached_tspan))}/{len(uncached_tspan)}")

    # 3. Apply replacements and validate XML on every modified SVG
    changed_files = 0
    changed_plain = 0
    changed_tspan = 0
    changed_decimal = 0
    diffs: list[str] = []

    for p in svgs:
        raw = p.read_text(encoding="utf-8")
        file_changed = False
        rel = p.relative_to(DIAG_ROOT)

        def repl_node(m: re.Match) -> str:
            nonlocal file_changed, changed_plain, changed_tspan, changed_decimal
            open_t, inner, close_t = m.group(1), m.group(2), m.group(3)
            if "<" not in inner:
                lead = inner[: len(inner) - len(inner.lstrip())]
                trail = inner[len(inner.rstrip()) :]
                plain = html.unescape(inner.strip())
                kind = classify_text(plain)
                if kind == "llm":
                    k = sha256_key("plain_v2", args.model, plain, 1)
                    dst = str(cache.get(k, plain))
                    if dst != plain:
                        file_changed = True
                        changed_plain += 1
                        if len(diffs) < 110:
                            diffs.append(f"  {rel}: {plain!r} -> {dst!r}")
                        return open_t + lead + xml_escape(dst) + trail + close_t
                elif kind == "decimal":
                    dst = convert_decimals(plain)
                    if dst != plain:
                        file_changed = True
                        changed_decimal += 1
                        if len(diffs) < 110:
                            diffs.append(f"  {rel} [dec]: {plain!r} -> {dst!r}")
                        return open_t + lead + xml_escape(dst) + trail + close_t
                return m.group(0)

            spans = TSPAN_RE.findall(inner)
            if not spans or any("<" in sp[1] for sp in spans):
                return m.group(0)
            joined = " ".join(html.unescape(sp[1]).strip() for sp in spans).strip()
            kind = classify_text(joined)
            if kind == "llm":
                k = sha256_key("tspan_v2", args.model, joined, len(spans))
                dst_raw = cache.get(k)
                if dst_raw is None:
                    return m.group(0)
                dst_lines = normalize_lines(dst_raw, len(spans))
                idx = 0
                node_changed = False

                def repl_sp(sm: re.Match) -> str:
                    nonlocal idx, node_changed
                    so, si, sc = sm.group(1), sm.group(2), sm.group(3)
                    orig = html.unescape(si).strip()
                    new_txt = dst_lines[idx]
                    idx += 1
                    if new_txt != orig:
                        node_changed = True
                    return so + xml_escape(new_txt) + sc

                new_inner = TSPAN_RE.sub(repl_sp, inner)
                if node_changed:
                    file_changed = True
                    changed_tspan += 1
                    if len(diffs) < 110:
                        diffs.append(f"  {rel} [tspan×{len(spans)}]: {joined[:70]!r} -> {' / '.join(dst_lines)[:90]!r}")
                    return open_t + new_inner + close_t
                return m.group(0)
            elif kind == "decimal":
                def repl_dec_sp(sm: re.Match) -> str:
                    nonlocal file_changed, changed_decimal
                    so, si, sc = sm.group(1), sm.group(2), sm.group(3)
                    orig = html.unescape(si)
                    new_txt = convert_decimals(orig)
                    if new_txt != orig:
                        file_changed = True
                        changed_decimal += 1
                        return so + xml_escape(new_txt) + sc
                    return sm.group(0)

                return open_t + TSPAN_RE.sub(repl_dec_sp, inner) + close_t
            return m.group(0)

        new_raw = TEXT_NODE_RE.sub(repl_node, raw)
        if file_changed:
            ET.fromstring(new_raw)  # fail hard before writing broken XML
            p.write_text(new_raw, encoding="utf-8")
            changed_files += 1

    out_lines = [
        f"=== Batch 4C Applied ({args.model}) ===",
        f"changed SVG files: {changed_files} / {len(svgs)}",
        f"plain nodes changed: {changed_plain}",
        f"tspan blocks changed: {changed_tspan}",
        f"decimal-only nodes changed: {changed_decimal}",
        f"cache entries: {len(cache)} ({args.cache})",
        "",
        "=== Sample diffs ===",
        *diffs,
    ]
    out_text = "\n".join(out_lines) + "\n"
    if len(out_text) > 14000:
        out_text = out_text[:13900] + "\n... (truncated)\n"
    args.report.write_text(out_text, encoding="utf-8")
    print(f"Applied to {changed_files}/{len(svgs)} SVGs (plain={changed_plain}, tspan={changed_tspan}, dec={changed_decimal}); report={args.report} ({args.report.stat().st_size} bytes)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
