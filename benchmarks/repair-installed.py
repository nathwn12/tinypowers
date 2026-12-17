import os,subprocess,json,time,tempfile,sys,pathlib
P=pathlib.Path
root=P.cwd()
sys.path.insert(0,str(root/'outputs/tinypowers'))
from tinypowers import context
exe=next((P(os.environ['LOCALAPPDATA'])/'Programs/muse').glob('muse-bin-*.exe'))
base=P.home()/'.codex/worktrees/tpbase/tinypowers'
import shutil
cases=[
("lo <= x <= hi","contains(lo,hi,x) must implement the half-open interval [lo,hi).","lo <= x < hi"),
("sum(xs)//len(xs)","mean(xs) returns the arithmetic mean of a nonempty list of integers without rounding.","sum(xs)/len(xs)"),
("min(0,max(100,x))","clamp(x) must constrain an integer to [0,100].","min(100,max(0,x))"),
("list(set(xs))","unique(xs) must preserve first occurrence order for strings.","list(dict.fromkeys(xs))")]
out=root/'outputs/repair-installed.jsonl'
for i,(expr,question,want) in enumerate(cases):
 code="def "+question.split()[0]+":\n    return "+expr+"\n"
 task="Fix the bug in subject.py. "+question+" Only edit the return expression. Use one expression, no imports."
 for arm in (['base','tiny'] if i%2==0 else ['tiny','base']):
    with tempfile.TemporaryDirectory() as d:
        subprocess.run(["git","init","-q",d],check=True)
        (P(d)/"subject.py").write_text(code)
        if arm=="base": shutil.copytree(base/"skills",P(d)/".agents/skills")
        roots=P.home()/".config/tinypowers/preview-roots.txt"
        assert not roots.exists()
        import atexit
        def cleanup(path=roots, expected=d):
            if path.exists() and path.read_text()==expected: path.unlink()
        atexit.register(cleanup)
        roots.write_text(d)
        start=time.perf_counter()
        hint='' if arm=='tiny' else json.loads(subprocess.check_output(['C:/Program Files/Git/bin/bash.exe','hooks/session-start'],cwd=base))['additionalContext']
        prompt=P(d)/'task.txt'
        prompt.write_text(hint+'\n\n'+task+' Use current source from context or read it if absent. No delegation. Use the file edit tool. Final response only DONE.',encoding='utf8')
        r=subprocess.run([exe,'exec','--model','muse-ember-1.1','--reasoning-effort','max','--trust-workspace','--disable-shell','--disable-web-tools','--max-model-steps','16','--disable-approval','--prompt-file',prompt],cwd=d,capture_output=True,timeout=240)
        cleanup()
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
        row=dict(i=i,arm=arm,seconds=round(time.perf_counter()-start,3),answer=ans[:100],ok=ok,rc=r.returncode)
        print(row,flush=True)
        if not ok: print(r.stderr.decode('utf8','replace')[-500:],flush=True)
        (root/f"work/installedfix{arm}{i}.log").write_bytes(r.stderr)
        with out.open('a') as f:print(json.dumps(row),file=f)
