"""Codex UserPromptSubmit hook for Tinypowers.

Reads the Codex hook JSON on stdin ({"prompt": ..., ...}) and writes
hookSpecificOutput.additionalContext on stdout, routing exactly like
tinypowers.route() in the plugin root. Fail-open: any error emits an
empty hint and exits 0, so a broken hook never blocks a Codex turn.
"""
import json
import sys
from pathlib import Path

root = Path(__file__).resolve().parent.parent.parent
sys.path.insert(0, str(root))

hint = ""
try:
    data = json.load(sys.stdin)
    task = data.get("prompt", "")
    if isinstance(task, str) and "[tinypowers/" not in task and "superpowers:using-superpowers" not in task:
        from tinypowers import route

        hint = route(task)
except Exception:
    hint = ""

print(json.dumps({"hookSpecificOutput": {"hookEventName": "UserPromptSubmit", "additionalContext": hint}}))
