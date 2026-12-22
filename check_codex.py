"""Verify the Codex installation follows upstream's native mechanism.

Upstream Superpowers deliberately registers no Codex hook: the source
manifest declares an empty hooks object to suppress Codex's
hooks/hooks.json auto-discovery, and portal packages omit hook
declarations. Codex surfaces skills natively from their descriptions.
Tinypowers keeps that contract; this check pins it plus skill wiring.
"""
import json
import re
import subprocess
import sys
from pathlib import Path

from tinypowers import BY_NAME

root = Path(__file__).resolve().parent
manifest = json.loads((root / ".codex-plugin" / "plugin.json").read_text(encoding="utf8"))
assert manifest.get("name") == "tinypowers", manifest.get("name")
assert manifest["hooks"] == {}, manifest.get("hooks")
assert manifest["skills"] == "./skills/", manifest.get("skills")
assert (root / manifest["skills"]).is_dir(), manifest["skills"]

skill_dirs = {p.parent.name for p in (root / "skills").glob("*/SKILL.md")}
assert skill_dirs == set(BY_NAME), skill_dirs ^ set(BY_NAME)
for name in sorted(skill_dirs):
    text = (root / "skills" / name / "SKILL.md").read_text(encoding="utf8")
    assert text.startswith("---\n"), name
    frontmatter = text.split("---\n")[1]
    fields = {}
    for line in frontmatter.splitlines():
        if ": " in line:
            key, value = line.split(": ", 1)
            fields[key.strip()] = value.strip()
    assert fields.get("name") == name, f"{name}: frontmatter name {fields.get('name')!r} != {name!r}"
    description = fields.get("description", "").strip().strip("\"'")
    assert len(description) >= 20, f"{name}: description too short ({len(description)} chars)"
    lowered = description.lower()
    assert "todo" not in lowered and "placeholder" not in lowered, f"{name}: description has placeholder text"

# Portal packaging deletes .hooks and must not inject hook declarations.
packaging = (root / "scripts" / "package-codex-plugin.sh").read_text(encoding="utf8")
assert "del(.hooks)" in packaging, "package-codex-plugin.sh must delete .hooks"
assert not re.search(r"\.hooks\s*=", packaging), "package-codex-plugin.sh must not assign .hooks"

# The CLI router remains available for manual use on any host.
out = subprocess.check_output(
    [sys.executable, str(root / "tinypowers.py"), "fix failing tests"],
    text=True, timeout=10,
)
assert out.startswith("[tinypowers/debug]"), out
print("Codex skills-only wiring verified:", len(skill_dirs), "skills, hooks suppressed per upstream")
