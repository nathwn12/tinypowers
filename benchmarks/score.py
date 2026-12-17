import json,statistics
from pathlib import Path
for f in sorted(Path("outputs").glob("*.jsonl")):
    rows = [json.loads(s) for s in f.read_text().splitlines()]
    if len(rows)%2: continue
    pairs=[{r["arm"]:r for r in rows[i:i+2]} for i in range(0,len(rows),2)]
    assert all(p['base']['i']==p['tiny']['i'] for p in pairs)
    a,b=[sum(p[k]['seconds'] for p in pairs) for k in ['base','tiny']]
    print(f.name, len(pairs), sum(r['ok'] and not r['rc'] for r in rows),round(a,3),round(b,3),round(100*(1-b/a),2),sum(p['base']['seconds']>p['tiny']['seconds'] for p in pairs))
