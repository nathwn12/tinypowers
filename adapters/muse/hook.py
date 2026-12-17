import sys, json
from pathlib import Path
here=Path(__file__).resolve().parent
sys.path.insert(0,str(here if (here/"tinypowers.py").is_file() else here.parent.parent))
from tinypowers import context
data=json.load(sys.stdin)
task=data.get("prompt","")
hint=""
if isinstance(task,str) and "[tinypowers/" not in task and "superpowers:using-superpowers" not in task:
    cwd=data.get("cwd")
    allowed=Path(__file__).with_name("preview-roots.txt")
    trusted=bool(cwd and allowed.is_file() and Path(cwd).resolve() in {Path(line) for line in allowed.read_text(encoding="utf-8-sig").splitlines() if Path(line).is_absolute()})
    hint=context(task,cwd,trusted=trusted)
print(json.dumps({"hookSpecificOutput":{"hookEventName":"UserPromptSubmit","additionalContext":hint}}))
