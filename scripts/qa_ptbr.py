#!/usr/bin/env python3
# Automated pt-BR QA checks for concepts, lessons, solutions, and Go generators.
import argparse, json, pathlib, re, subprocess, sys

IMPERIAL_RE = re.compile(
    r"\b(inch|inches|foot|feet|yard|yards|mile|miles|pound|pounds|ounce|ounces|gallon|gallons|quart|quarts|pint|pints|fahrenheit|acre|acres|polegada|polegadas|jarda|jardas|milha|milhas|libra|libras|onça|onças|galão|galões|pé|pés)\b",
    re.I,
)
# Match emoji/pictograph ranges matching web/next-app/test/noEmoji.test.ts spirit
EMOJI_RE = re.compile(
    "[\U0001F300-\U0001FAFF\U00002600-\U000027BF]"
)
VAR_RE = re.compile(r"\[\[([a-zA-Z0-9_]+)\]\]")

def git_show(ref, path):
    res = subprocess.run(["git", "show", f"{ref}:{path}"], capture_output=True, text=True)
    return res.stdout if res.returncode == 0 else None

def check_katex(text, path, errs):
    no_nl = text.replace("\\\\", "")
    if no_nl.count("\\(") != no_nl.count("\\)"):
        errs.append(f"{path}: unbalanced \\( \\)")
    if no_nl.count("\\[") != no_nl.count("\\]"):
        errs.append(f"{path}: unbalanced \\[ \\]")
    # Strip escaped \$ before counting $
    stripped = text.replace("\\$", "")
    no_dd = stripped.replace("$$", "")
    if stripped.count("$$") % 2 != 0:
        errs.append(f"{path}: unbalanced $$")
    if no_dd.count("$") % 2 != 0:
        errs.append(f"{path}: unbalanced $")

def check_text_hygiene(text, path, errs, warns):
    if EMOJI_RE.search(text):
        errs.append(f"{path}: contains emoji")
    m = IMPERIAL_RE.findall(text)
    if m:
        warns.append(f"{path}: imperial unit(s) {sorted(set(x.lower() for x in m))}")

def check_concepts(paths, ref, errs, warns):
    for p in paths:
        cur = json.loads(pathlib.Path(p).read_text(encoding="utf-8"))
        check_text_hygiene(json.dumps(cur, ensure_ascii=False), p, errs, warns)
        raw_orig = git_show(ref, p)
        if raw_orig is None:
            continue
        orig = json.loads(raw_orig)
        if len(cur) != len(orig):
            errs.append(f"{p}: count {len(cur)} != {len(orig)}")
            continue
        for c, o in zip(cur, orig):
            if c.keys() != o.keys():
                errs.append(f"{p}: keys mismatch for {o.get('id')}")
                break
            for k in o:
                if k != "label" and c[k] != o[k]:
                    errs.append(f"{p}: non-label field {k!r} changed for {o.get('id')}")
                    break

def check_markdown(paths, errs, warns):
    for p in paths:
        txt = pathlib.Path(p).read_text(encoding="utf-8")
        check_katex(txt, p, errs)
        check_text_hygiene(txt, p, errs, warns)

def check_kp(paths, ref, errs, warns):
    for p in paths:
        txt = pathlib.Path(p).read_text(encoding="utf-8")
        cur = json.loads(txt)
        check_katex(txt, p, errs)
        check_text_hygiene(txt, p, errs, warns)
        raw_orig = git_show(ref, p)
        if raw_orig is not None:
            orig = json.loads(raw_orig)
            if len(cur) != len(orig):
                errs.append(f"{p}: KP count {len(cur)} != {len(orig)}")
            else:
                for c, o in zip(cur, orig):
                    if c.keys() != o.keys() or len(c.get("subgoals", [])) != len(o.get("subgoals", [])):
                        errs.append(f"{p}: KP structure/subgoals mismatch")
                        break

def check_solutions(paths, ref, errs, warns):
    for p in paths:
        txt = pathlib.Path(p).read_text(encoding="utf-8")
        cur = json.loads(txt)
        check_katex(txt, p, errs)
        check_text_hygiene(txt, p, errs, warns)
        raw_orig = git_show(ref, p)
        if raw_orig is not None:
            orig = json.loads(raw_orig)
            if cur.get("concept") != orig.get("concept"):
                errs.append(f"{p}: concept changed")
            if len(cur.get("steps", [])) != len(orig.get("steps", [])):
                errs.append(f"{p}: steps len mismatch")
            if sorted(VAR_RE.findall(txt)) != sorted(VAR_RE.findall(raw_orig)):
                errs.append(f"{p}: [[var]] placeholder mismatch")

def check_go(paths, errs, warns):
    for p in paths:
        txt = pathlib.Path(p).read_text(encoding="utf-8")
        check_text_hygiene(txt, p, errs, warns)

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--ref", default="upstream-snapshot")
    ap.add_argument("--concepts", nargs="*", default=[])
    ap.add_argument("--markdown", nargs="*", default=[])
    ap.add_argument("--kp", nargs="*", default=[])
    ap.add_argument("--solutions", nargs="*", default=[])
    ap.add_argument("--go", nargs="*", default=[])
    args = ap.parse_args()

    errs, warns = [], []
    check_concepts(args.concepts, args.ref, errs, warns)
    check_markdown(args.markdown, errs, warns)
    check_kp(args.kp, args.ref, errs, warns)
    check_solutions(args.solutions, args.ref, errs, warns)
    check_go(args.go, errs, warns)

    for w in warns:
        print("WARN:", w)
    for e in errs:
        print("ERR:", e)
    print(f"QA summary: {len(errs)} errors, {len(warns)} warnings")
    sys.exit(1 if errs else 0)

if __name__ == "__main__":
    main()
