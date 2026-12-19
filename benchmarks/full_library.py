import os,subprocess,json,time,tempfile,sys,pathlib
P=pathlib.Path
root=P(__file__).resolve().parents[1]
sys.path.insert(0,str(root))
from tinypowers import context, route
exe=next((P(os.environ['LOCALAPPDATA'])/'Programs/muse').glob('muse-bin-*.exe'))
base=P.home()/'.codex/worktrees/tpbase/tinypowers'
import shutil
cases=[
("lo <= x <= hi","contains(lo,hi,x) must implement the half-open interval [lo,hi).","lo <= x < hi"),
("sum(xs)//len(xs)","mean(xs) returns the arithmetic mean of a nonempty list of integers without rounding.","sum(xs)/len(xs)"),
("min(0,max(100,x))","clamp(x) must constrain an integer to [0,100].","min(100,max(0,x))"),
("list(set(xs))","unique(xs) must preserve first occurrence order for strings.","list(dict.fromkeys(xs))")]
out=P(sys.argv[1])
if out.exists(): raise FileExistsError(out)
assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=base).startswith(b'522986d')
assert not subprocess.check_output(['git','status','--porcelain'],cwd=base)
REPEATS=int(os.environ.get("REPEATS","1"))
ARMS=['base','tiny','tiny-nopreview']
run_index=0
for rep in range(REPEATS):
 for i,(expr,question,want) in enumerate(cases):
  code="def "+question.split()[0]+":\n    return "+expr+"\n"
  task="Fix the bug in subject.py. "+question+" Only edit the return expression. Use one expression, no imports."
  arms=ARMS[run_index%len(ARMS):]+ARMS[:run_index%len(ARMS)] if run_index%2 else list(reversed(ARMS[run_index%len(ARMS):]+ARMS[:run_index%len(ARMS)]))
  run_index+=1
  for arm in arms:
    with tempfile.TemporaryDirectory() as d:
        subprocess.run(["git","init","-q",d],check=True)
        (P(d)/"subject.py").write_text(code)
        shutil.copytree((base if arm=="base" else root)/"skills",P(d)/".agents/skills")
        start=time.perf_counter()
        if arm=='tiny':
            hint=subprocess.check_output([sys.executable,'-c','from tinypowers import context; import sys; print(context(sys.argv[1],sys.argv[2],trusted=True))',task,d],cwd=root).decode().strip()
        elif arm=='tiny-nopreview':
            hint=route(task)
        else:
            hint=json.loads(subprocess.check_output(['C:/Program Files/Git/bin/bash.exe','hooks/session-start'],cwd=base))['additionalContext']
        prompt=P(d)/'task.txt'
        source_line=' Use current source from context or read it if absent.' if arm=='tiny' else ' Read the source file before editing.'
        prompt.write_text(hint+'\n\n'+task+source_line+' No delegation. Use the file edit tool. Final response only DONE.',encoding='utf8')
        r=subprocess.run([exe,'exec','--json','--model','muse-ember-1.1','--reasoning-effort','max','--trust-workspace','--disable-shell','--disable-web-tools','--max-model-steps','16','--disable-approval','--prompt-file',prompt],cwd=d,capture_output=True,timeout=240)
        ans=r.stdout.decode('utf8','replace').strip()
        import ast
        result=(P(d)/"subject.py").read_text()
        def canonical(src): return ast.dump(ast.parse(src))
        options=[want]
        if i==2: options+=["max(0,min(x,100))","min(100,max(x,0))","max(0,min(100,x))"]
        ok=any(canonical(result)==canonical(code.replace(expr,opt)) for opt in options)
        if ok:
            env={}
            exec(result,env)
            f=env[question.split("(")[0]]
            tests=[ [((1,4,n),1<=n<4) for n in range(-2,7)],
                    [((a,),sum(a)/len(a)) for a in [[1,2],[-4,5],[1],[1,2,4]]],
                    [((n,),max(0,min(n,100))) for n in range(-10,111)],
                    [((a,),list(dict.fromkeys(a))) for a in [[],["z","a","z"],["a","a"],["x","z","y"]]] ][i]
            ok=all(f(*args)==expected for args,expected in tests)
        ans=result
        # Token totals come from the final run.usage event, whose
        # payload.models[] entries carry input/cached/output/reasoning
        # token counts. Earlier captures truncated the raw event at 500
        # characters, losing these numeric fields entirely.
        tokens=dict(input_tokens=0,cached_tokens=0,output_tokens=0,reasoning_tokens=0)
        calls=0
        for line in r.stdout.decode('utf8','replace').splitlines():
            try: ev=json.loads(line)
            except ValueError: continue
            if ev.get('payload_type')!='run.usage': continue
            payload=ev.get('payload',{})
            calls=payload.get('calls',0) if isinstance(payload.get('calls'),int) else 0
            tokens=dict.fromkeys(tokens,0)
            for m in payload.get('models',[]):
                for k in tokens:
                    if isinstance(m.get(k),int): tokens[k]+=m[k]
        row=dict(rep=rep,i=i,arm=arm,preview=(arm=='tiny'),seconds=round(time.perf_counter()-start,3),answer=ans[:100],hint_bytes=len(hint.encode()),ok=ok and r.returncode==0,rc=r.returncode,calls=calls,tokens=tokens)
        print(row,flush=True)
        if not ok: print(r.stderr.decode('utf8','replace')[-500:],flush=True)

        with out.open('a') as f:print(json.dumps(row),file=f)
