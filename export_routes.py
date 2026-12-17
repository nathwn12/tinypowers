"""Regenerate OpenCode data without a Python process at prompt time."""
from pathlib import Path
import json
from tinypowers import BASE,RULES,NEGATED
p = Path(__file__).parent / "adapters/opencode/routes.json"
p.write_text(json.dumps(dict(base=BASE,rules=RULES,negated=NEGATED.pattern),indent=2)+"\n", encoding="utf8")
