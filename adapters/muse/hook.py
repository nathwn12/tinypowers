import sys, json
from pathlib import Path
here=Path(__file__).resolve().parent
sys.path.insert(0,str(here if (here/"tinypowers.py").is_file() else here.parent.parent))
from tinypowers import context
data=json.load(sys.stdin)
task=data.get("prompt","")
hint=""
if isinstance(task,str) and "[tinypowers/" not in task and "superpowers:using-superpowers" not in task:
    # Route the assignment only. The model still receives all launcher constraints.
    header, separator, body = task.partition("\n")
    worker = bool(separator and header.startswith("You are a single Muse worker managed by ")
                  and header.rstrip().endswith("Report evidence and limitations."))
    if worker:
        task = body
    cwd=data.get("cwd")
    allowed=Path(__file__).with_name("preview-roots.txt")
    trusted=bool(cwd and allowed.is_file() and Path(cwd).resolve() in {Path(line) for line in allowed.read_text(encoding="utf-8-sig").splitlines() if Path(line).is_absolute()})
    try:
        hint=context(task,cwd,trusted=trusted and not worker)
        if worker and hint.startswith(("[tinypowers/orchestrate]", "[tinypowers/workers]")):
            hint=""
    except (OSError, UnicodeError, IndexError):
        hint=""
print(json.dumps({"hookSpecificOutput":{"hookEventName":"UserPromptSubmit","additionalContext":hint}}))
