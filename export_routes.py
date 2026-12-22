"""Export a single versioned catalog of intent patterns and skill cards.

All adapters consume routes.json (intent patterns) and cards.json
(per-skill short/checklist text) verbatim, so neither re-parses SKILL.md
or re-implements procedure extraction. The Python router remains the
reference implementation and reads SKILL.md live.
"""
import json
from pathlib import Path
from tinypowers import BASE, BY_NAME, RULES, NEGATED, INTENTS, FOLLOWUP, procedure

root = Path(__file__).resolve().parent
data = dict(base=BASE, names={key: value[1] for key,value in RULES.items()},
            negated=NEGATED, intents=INTENTS, followup=FOLLOWUP)
cards = {name: dict(short=procedure(name), checklist=procedure(name, level="checklist"))
         for name in BY_NAME}
for adapter in ("opencode", "muse", "claude"):
    (root/"adapters"/adapter/"routes.json").write_bytes(
        (json.dumps(data,indent=2)+"\n").encode())
    (root/"adapters"/adapter/"cards.json").write_bytes(
        (json.dumps(cards,indent=2,ensure_ascii=False)+"\n").encode())
