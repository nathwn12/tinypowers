"""Verify the Codex installation follows upstream's native mechanism.

Upstream Superpowers deliberately registers no Codex hook: the source
manifest declares an empty hooks object to suppress Codex's
hooks/hooks.json auto-discovery, and portal packages omit hook
declarations. Codex surfaces skills natively from their descriptions.
Tinypowers keeps that contract; this check pins it plus skill wiring.
"""
import json
import subprocess
import sys
from pathlib import Path

from tinypowers import BY_NAME

root = Path(__file__).resolve().parent
manifest = json.loads((root / ".codex-plugin" / "plugin.json").read_text(encoding="utf8"))
assert manifest["hooks"] == {}, manifest.get("hooks")
assert manifest["skills"] == "./skills/", manifest.get("skills")

skill_dirs = {p.parent.name for p in (root / "skills").glob("*/SKILL.md")}
assert skill_dirs == set(BY_NAME), skill_dirs ^ set(BY_NAME)
for name in sorted(skill_dirs):
    text = (root / "skills" / name / "SKILL.md").read_text(encoding="utf8")
    assert text.startswith("---\n"), name
    frontmatter = text.split("---\n")[1]
    assert f"name: {name}" in frontmatter, name
    assert "description:" in frontmatter, name

# The CLI router remains available for manual use on any host.
out = subprocess.check_output(
    [sys.executable, str(root / "tinypowers.py"), "fix failing tests"],
    text=True, timeout=10,
)
assert out.startswith("[tinypowers/debug]"), out
print("Codex skills-only wiring verified:", len(skill_dirs), "skills, hooks suppressed per upstream")
