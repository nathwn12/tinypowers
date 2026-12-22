"""Claude UserPromptSubmit routing hook.

Reads stdin JSON {"prompt": ...}, prints route(prompt) as
hookSpecificOutput.additionalContext, and stays silent (no stdout,
exit 0) when there is nothing to add. Fails open on any error.
"""
import sys, json
from pathlib import Path

try:
    here = Path(__file__).resolve().parent
    sys.path.insert(0, str(here if (here / "tinypowers.py").is_file() else here.parent.parent))
    from tinypowers import route
    data = json.load(sys.stdin)
    if not isinstance(data, dict):
        raise ValueError("hook payload must be a JSON object")
    event = data.get("hook_event_name")
    if isinstance(event, str) and event != "UserPromptSubmit":
        raise ValueError("not a UserPromptSubmit payload")
    task = data.get("prompt", "")
    if isinstance(task, str) and "[tinypowers/" not in task and "superpowers:using-superpowers" not in task:
        hint = route(task)
        if hint:
            print(json.dumps({"hookSpecificOutput": {"hookEventName": "UserPromptSubmit", "additionalContext": hint}}))
except Exception:
    pass
