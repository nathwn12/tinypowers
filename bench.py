"""Sequential paired hook-to-verified-output benchmark, no model or harness changes."""
import json, statistics, subprocess, sys, tempfile, time
from pathlib import Path
from tinypowers import route

base = Path(sys.argv[1]).resolve()
bash = sys.argv[2]
assert subprocess.check_output(["git","rev-parse","--short","HEAD"],cwd=base).strip().startswith(b"522986d")
assert not subprocess.check_output(["git","status","--porcelain"],cwd=base)
tasks = [
    ("fix the off-by-one bug","debug","x+1",5),
    ("implement doubling","build","x*2",8),
    ("optimize the square","speed","x*x",16),
    ("verify floor division","verify","x//2",2),
    ("review parity","review","x%2",0),
]
def trial(arm, case):
    task, mode, expr, expected = case
    with tempfile.TemporaryDirectory() as d:
        start = time.perf_counter_ns()
        if arm == "base":
            raw = subprocess.check_output([bash,"hooks/session-start"],cwd=base)
            hint = json.loads(raw)["additionalContext"]
            assert "using-superpowers" in hint
        else:
            hint = route(task)
            assert hint.startswith("[tinypowers/"+mode+"]")
        payload = json.dumps([hint,task]).encode()
        assert json.loads(payload) == [hint,task]
        ready = time.perf_counter_ns()
        # Fixed replay controls for model variability. Both arms execute identical code.
        p = Path(d)/"solution.py"
        p.write_text("def solve(x): return "+expr+"\nprint(solve(4))\n")
        result = subprocess.check_output([sys.executable,"-I",str(p)],cwd=d)
        assert int(result)==expected
        end = time.perf_counter_ns()
        return dict(bytes=len(payload),ready_ms=(ready-start)/1e6,total_ms=(end-start)/1e6)
rows=[]
for i in range(30):
    row={"case":tasks[i%5][0]}
    for arm in (["base","tiny"] if i%2==0 else ["tiny","base"]):
        row[arm]=trial(arm,tasks[i%5])
    rows.append(row)
for metric in ("bytes","ready_ms","total_ms"):
    print(metric,*(statistics.median(r[a][metric] for r in rows) for a in ("base","tiny")),sum(r["tiny"][metric]<r["base"][metric] for r in rows),file=sys.stderr)
print(json.dumps(rows,indent=2))
