"""Generate manuals.blood embedding the 17 SKILL.md manuals as raw strings.

Reads each skill's SKILL.md from the Go twin's embedded library source,
normalizes CRLF to LF (mirroring strings.ReplaceAll in router.go), and
emits manual_for(name) -> Option<str> plus skill_names() -> Vec<str>.
Hash count per raw string is chosen so the closing delimiter never
appears in the content.
"""
import re
import sys
from pathlib import Path

SKILLS_ROOT = Path(r"C:\Users\nathan\.config\muse\work\runs\tinypowers-universal-router\src\skills")
APP_DIR = Path(__file__).resolve().parent


def namespace_of() -> str:
    pkg = (APP_DIR / "package.blood").read_text(encoding="utf-8")
    m = re.search(r'entry:\s*"([^"]+)\.main"', pkg)
    if not m:
        raise SystemExit("package.blood: no entry \"<ns>.main\" found")
    return m.group(1).replace("-", "_")


def hash_count(content: str) -> int:
    n = 1
    while ('"' + "#" * n) in content:
        n += 1
    return n


def main() -> int:
    ns = namespace_of()
    names = sorted(
        p.name for p in SKILLS_ROOT.iterdir()
        if p.is_dir() and (p / "SKILL.md").is_file()
    )
    if len(names) != 17:
        raise SystemExit(f"expected 17 skills, found {len(names)}: {names}")
    out = [f"namespace {ns}", ""]
    out.append("pub fn manual_for(name: str) -> Option<str> {")
    out.append("    match name {")
    for name in names:
        raw = (SKILLS_ROOT / name / "SKILL.md").read_bytes()
        content = raw.decode("utf-8").replace("\r\n", "\n")
        n = hash_count(content)
        hashes = "#" * n
        out.append(f'        "{name}" => .Some(r{hashes}"{content}"{hashes}),')
        print(f"{name}: {len(content)} chars, r{hashes}")
    out.append("        _ => .None,")
    out.append("    }")
    out.append("}")
    out.append("")
    out.append("pub fn skill_names() -> Vec<str> {")
    out.append("    let names: Vec<str> = Vec.new()")
    for name in names:
        out.append(f'    names.push("{name}")')
    out.append("    names")
    out.append("}")
    dest = APP_DIR / "manuals.blood"
    dest.write_text("\n".join(out) + "\n", encoding="utf-8", newline="\n")
    print(f"wrote {dest} ({dest.stat().st_size} bytes, namespace {ns})")
    return 0


if __name__ == "__main__":
    sys.exit(main())
