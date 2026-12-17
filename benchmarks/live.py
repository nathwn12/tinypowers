import os,subprocess,json,time,tempfile,sys,pathlib
P=pathlib.Path
root=P.cwd()
sys.path.insert(0,str(root/'outputs/tinypowers'))
from tinypowers import route
exe=next((P(os.environ['LOCALAPPDATA'])/'Programs/muse').glob('muse-bin-*.exe'))
base=P.home()/'.codex/worktrees/tpbase/tinypowers'
cases=[
('Fix the bug in Python expression x-1 to increment integer x.', 'x+1'),
('Implement doubling integer x in Python.', 'x*2'),
('Optimize sum([x,x,x]) to one multiplication in Python.', 'x*3'),
('Fix the bug in Python expression x+1 to decrement integer x.', 'x-1'),
('Implement the square of integer x using one multiplication in Python.', 'x*x'),
('Optimize sum([x,x,x,x]) to one multiplication in Python.', 'x*4')]
out=root/'outputs/live.jsonl'
for i,(task,want) in enumerate(cases):
 for arm in (['base','tiny'] if i%2==0 else ['tiny','base']):
    with tempfile.TemporaryDirectory() as d:
        start=time.perf_counter()
        hint=route(task) if arm=='tiny' else json.loads(subprocess.check_output(['C:/Program Files/Git/bin/bash.exe','hooks/session-start'],cwd=base))['additionalContext']
        prompt=P(d)/'task.txt'
        prompt.write_text(hint+'\n\n'+task+' Return only the expression with x first, no spaces or formatting. No tools or delegation. This is a standalone expression question.',encoding='utf8')
        r=subprocess.run([exe,'exec','--model','muse-ember-1.1','--reasoning-effort','max','--disable-shell','--disable-write','--disable-web-tools','--max-model-steps','3','--prompt-file',prompt],cwd=d,capture_output=True,timeout=120)
        ans=r.stdout.decode('utf8','replace').strip()
        ok=ans==want
        row=dict(i=i,arm=arm,seconds=round(time.perf_counter()-start,3),answer=ans[:100],ok=ok,rc=r.returncode)
        print(row,flush=True)
        if not ok: print(r.stderr.decode('utf8','replace')[-500:],flush=True)
        if r.returncode or (not ok and i==0):sys.exit(1)
        with out.open('a') as f:print(json.dumps(row),file=f)
