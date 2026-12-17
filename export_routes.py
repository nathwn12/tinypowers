"""Export a single versioned catalog of intent patterns for both adapters."""
import json
from pathlib import Path
from tinypowers import BASE, RULES, NEGATED, INTENTS, FOLLOWUP

root = Path(__file__).resolve().parent
data = dict(base=BASE, names={key: value[1] for key,value in RULES.items()},
            negated=NEGATED, intents=INTENTS, followup=FOLLOWUP)
for adapter in ("opencode", "muse"):
    (root/"adapters"/adapter/"routes.json").write_bytes(
        (json.dumps(data,indent=2)+"\n").encode())
