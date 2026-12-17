"""Regenerate OpenCode data without a Python process at prompt time."""
from pathlib import Path
import json
from tinypowers import BASE,RULES
p = Path(__file__).parent / "adapters/opencode/routes.json"
p.write_text(json.dumps(dict(base=BASE,rules=RULES),indent=2)+"\n", encoding="utf8")
