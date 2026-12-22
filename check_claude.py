"""Contract tests for the Claude adapters: hooks.json wiring, the
UserPromptSubmit routing hook, SessionStart short-only injection,
and byte parity of the exported routes/cards with the Muse adapter.
Stdlib only. Run: python check_claude.py
"""
import json
import os
import shutil
import subprocess
import sys
from pathlib import Path

from tinypowers import procedure, route

root = Path(__file__).resolve().parent
HOOK = root / "adapters" / "claude" / "hook.py"

# --- hooks.json wiring -------------------------------------------------
cfg = json.loads((root / "hooks" / "hooks.json").read_text(encoding="utf-8"))
hooks = cfg["hooks"]
assert "SessionStart" in hooks, "hooks.json missing SessionStart"
assert "UserPromptSubmit" in hooks, "hooks.json missing UserPromptSubmit"


def commands(event):
    return [h.get("command", "") + " " + h.get("powershell", "")
            for entry in hooks[event] for h in entry["hooks"]]


assert any("run-hook.cmd" in c and "session-start" in c for c in commands("SessionStart")), \
    "SessionStart entry no longer invokes session-start"
assert any("adapters/claude/hook.py" in c for c in commands("UserPromptSubmit")), \
    "UserPromptSubmit entry does not invoke adapters/claude/hook.py"
print("PASS hooks.json parses; SessionStart + UserPromptSubmit wired")

# --- generated routes/cards byte parity with the muse adapter ----------
for name in ("routes.json", "cards.json"):
    claude = (root / "adapters" / "claude" / name).read_bytes()
    muse = (root / "adapters" / "muse" / name).read_bytes()
    assert claude == muse, f"adapters/claude/{name} differs from adapters/muse/{name}"
    print(f"PASS adapters/claude/{name} byte-identical to muse ({len(claude)} bytes)")

# --- UserPromptSubmit hook ---------------------------------------------
def run_prompt(task):
    data = json.dumps({"prompt": task}).encode()
    r = subprocess.run([sys.executable, str(HOOK)], input=data,
                       capture_output=True, timeout=10, cwd=root)
    return r.returncode, r.stdout.decode("utf-8", "replace")


def context_for(task):
    rc, out = run_prompt(task)
    assert rc == 0, (task, rc)
    if not out:
        return ""
    payload = json.loads(out)
    specific = payload["hookSpecificOutput"]
    assert specific["hookEventName"] == "UserPromptSubmit", task
    return specific["additionalContext"]


# Oracle cases (route() is the reference; hint must equal it exactly).
assert context_for("fix failing tests") == route("fix failing tests") != ""
for task in ("what is a bug?", "skip tinypowers fix it", ""):
    rc, out = run_prompt(task)
    assert rc == 0 and out == "", (task, rc, out)
    assert route(task) == ""
assert context_for("fix failing tests. No delegation.") == route("fix failing tests. No delegation.") != ""
print("PASS UserPromptSubmit oracle cases (debug hint / empty / skip / empty / negated-delegation)")

EXTRA = [
    "review the code",
    "write an implementation plan for the migration",
    "brainstorm onboarding ideas",
    "add a login feature",
    "optimize the latency of the API",
    "what is recursion?",
    "thanks",
    "please use tinypowers debug",
    "fix the flaky test",
    "verify the build passes",
    "write tests for the parser",
    "delegate independent investigations to workers",
]
for task in EXTRA:
    expected = route(task)
    rc, out = run_prompt(task)
    assert rc == 0, (task, rc)
    if expected:
        assert context_for(task) == expected, task
    else:
        assert out == "", (task, out)
print(f"PASS UserPromptSubmit extra loop ({len(EXTRA)} tasks match route())")

# Duplicate suppression mirrors the muse hook.
for task in ("[tinypowers/debug] fix failing tests",
             "superpowers:using-superpowers fix failing tests"):
    rc, out = run_prompt(task)
    assert rc == 0 and out == "", (task, rc, out)
print("PASS UserPromptSubmit duplicate suppression")

# Fail open: malformed stdin is silent, exit 0, never a crash.
for raw in (b"not json", b"", b'{"prompt": 42}', b'{"other": 1}'):
    r = subprocess.run([sys.executable, str(HOOK)], input=raw,
                       capture_output=True, timeout=10, cwd=root)
    assert r.returncode == 0 and r.stdout == b"", (raw, r.returncode, r.stdout, r.stderr)
print("PASS UserPromptSubmit fail-open on malformed stdin")

# --- SessionStart short-only injection ---------------------------------
def find_bash():
    candidates = [
        Path("C:/Program Files/Git/bin/bash.exe"),
        Path("C:/Program Files (x86)/Git/bin/bash.exe"),
    ]
    if os.environ.get("LOCALAPPDATA"):
        candidates.append(Path(os.environ["LOCALAPPDATA"]) / "Programs" / "Git" / "bin" / "bash.exe")
    for candidate in candidates:
        if candidate.is_file():
            return str(candidate)
    found = shutil.which("bash")
    if found:
        resolved = Path(found).resolve()
        parts = {p.lower() for p in resolved.parts}
        if not ({"sysnative", "windowssapps"} & parts) and \
                resolved.parent.name.lower() != "system32":
            return found
    return None


bash = find_bash()
assert bash, "Git bash not found; cannot run hooks/session-start"
env = dict(os.environ)
env["CLAUDE_PLUGIN_ROOT"] = str(root)
for var in ("COPILOT_CLI", "MUSE_PLUGIN_ROOT", "CURSOR_PLUGIN_ROOT"):
    env.pop(var, None)
r = subprocess.run([bash, str(root / "hooks" / "session-start")],
                   capture_output=True, timeout=30, cwd=root, env=env)
assert r.returncode == 0, r.stderr.decode("utf-8", "replace")
payload = json.loads(r.stdout.decode("utf-8"))
ctx = payload.get("hookSpecificOutput", {}).get("additionalContext") or payload.get("additionalContext", "")
assert ctx, "SessionStart produced no additionalContext"
short = procedure("using-superpowers")
assert short in ctx, "SessionStart injection lacks the using-superpowers short text"
for marker in ("<!-- detailed workflow -->", "Red Flags", "1% chance"):
    assert marker not in ctx, f"SessionStart injection is not short-only: contains {marker!r}"
skill_bytes = (root / "skills" / "using-superpowers" / "SKILL.md").read_bytes()
injected = len(ctx.encode("utf-8"))
assert injected < len(skill_bytes), (injected, len(skill_bytes))
print(f"PASS SessionStart short-only injection ({injected} bytes < SKILL.md {len(skill_bytes)} bytes)")

print("OK check_claude: all contract tests passed")
