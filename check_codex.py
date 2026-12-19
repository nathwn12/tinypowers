"""Verify the Codex plugin hook routes exactly like the reference router.

The hook script is adapter-local (adapters/codex/hook.py) and reads the
prompt from stdin, mirroring adapters/muse/hook.py. It must fail open:
malformed input yields an empty hint with exit 0, never a crash.
"""
import json
import subprocess
import sys
from pathlib import Path

from tinypowers import route

root = Path(__file__).resolve().parent
manifest = json.loads((root / ".codex-plugin" / "plugin.json").read_text(encoding="utf8"))
assert manifest["hooks"] == "./adapters/codex/hooks.json", manifest.get("hooks")
hooks_path = root / "adapters/codex/hooks.json"
hooks = json.loads(hooks_path.read_text(encoding="utf8"))["hooks"]
assert set(hooks) == {"UserPromptSubmit"}, hooks.keys()
hook = hooks["UserPromptSubmit"][0]["hooks"][0]
assert hook["type"] == "command"
assert "adapters/codex/hook.py" in hook["command"], hook
assert "adapters/codex/hook.py" in hook.get("commandWindows", ""), hook
# Codex aliases commandWindows/command_windows to one field; declaring
# both is a duplicate-field parse error that rejects the whole config.
assert "command_windows" not in hook, hook
assert "session-start" not in json.dumps(hooks)

hook_script = root / "adapters/codex/hook.py"

def run(payload):
    result = subprocess.run(
        [sys.executable, "-I", str(hook_script)], input=payload,
        capture_output=True, timeout=10, cwd=root,
    )
    assert result.returncode == 0, result.stderr.decode("utf8", "replace")
    return json.loads(result.stdout)["hookSpecificOutput"]["additionalContext"]

from test_routes import INTENT_CASES

tasks = list(INTENT_CASES) + [
    "fix failing tests", "delegate tests", "tinypowers checklist brainstorming",
    "review the code", "hello", "skip tinypowers fix it",
]
for task in tasks:
    actual = run(json.dumps(dict(prompt=task, cwd=str(root))).encode())
    assert actual == route(task), task

assert run(json.dumps(dict(prompt="[tinypowers/debug] fix the test")).encode()) == ""
assert run(b"not json") == ""
assert run(json.dumps(dict(prompt=42)).encode()) == ""
print("Codex hook verified", len(tasks), "routes plus fail-open cases")
