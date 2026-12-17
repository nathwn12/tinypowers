import os,subprocess,json,time,tempfile,sys,pathlib
P=pathlib.Path
root=P.cwd()
sys.path.insert(0,str(root/'outputs/tinypowers'))
from tinypowers import context
exe=next((P(os.environ['LOCALAPPDATA'])/'Programs/muse').glob('muse-bin-*.exe'))
base=P.home()/'.codex/worktrees/tpbase/tinypowers'
import shutil
cases=[
("def contains(lo,hi,x):\n    return lo <= x <= hi","Half-open interval [lo,hi). Which boundary is wrong? Answer upper or lower.","upper"),
("def mean(xs):\n    return sum(xs)//len(xs)","Arithmetic mean for nonempty integer lists. Which operator should replace //?","/"),
("def clamp(x):\n    return min(0,max(100,x))","Clamp x into [0,100]. Keeping constants in place, what should the outer function be?","max"),
("def unique(xs):\n    return list(set(xs))","Preserve first occurrence order for strings. Does this guarantee order? Answer yes or no.","no")]
out=root/'outputs/review-installed.jsonl'
for i,(code,question,want) in enumerate(cases):
 task="Review subject.py for a bug. "+question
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
        prompt.write_text(hint+'\n\n'+task+' Use current source from context or read it if absent. No delegation or edits. Final response only the requested single word or symbol.',encoding='utf8')
        r=subprocess.run([exe,'exec','--model','muse-ember-1.1','--reasoning-effort','max','--trust-workspace','--disable-shell','--disable-write','--disable-web-tools','--max-model-steps','10','--prompt-file',prompt],cwd=d,capture_output=True,timeout=120)
        cleanup()
        ans=r.stdout.decode('utf8','replace').strip()
        ok=ans.lower().strip(" .`")==want
        row=dict(i=i,arm=arm,seconds=round(time.perf_counter()-start,3),answer=ans[:100],ok=ok,rc=r.returncode)
        print(row,flush=True)
        if not ok: print(r.stderr.decode('utf8','replace')[-500:],flush=True)
        (root/f"work/installed{arm}{i}.log").write_bytes(r.stderr)
        with out.open('a') as f:print(json.dumps(row),file=f)
