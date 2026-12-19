import json,os,subprocess,sys
from pathlib import Path
from tinypowers import route,RULES

tasks=["fix failing tests, no delegation","Fix the failing test. Read only the systematic debugging skill. No file changes or delegation.","fix failing tests","add coverage","verify output","speed up performance","audit changes",
       "review comments","make a worktree","execute the plan","write a skill","finish the branch",
       "what is a bug?","hello","skip tinypowers fix it","design an API","tinypowers"]
tasks += ["tinypowers "+k for k in RULES] + [v[1] for v in RULES.values()]
from test_routes import INTENT_CASES
tasks += ["Fix a failing test. No other tools, files or delegation."]
tasks += list(INTENT_CASES) + ["tinypowers checklist "+v[1] for v in RULES.values()]
js="""
import plugin from './index.js'
const hooks={}
const catalog=[]
await plugin.setup({skill:{transform:cb=>cb({add:s=>catalog.push(s)})},session:{hook:(name,cb)=>{hooks[name]=cb}}})
if(new Set(catalog.map(s=>s.id)).size!==17 || catalog.some(s=>!s.path||!s.description||s.content.length<500)) throw Error("incomplete catalog")
const tasks=JSON.parse(process.argv[1])
await plugin.setup({client:{}})
const guarded={}
await plugin.setup({skill:{transform:()=>{}},session:{
  hook:(key,fn)=>{guarded[key]=fn},
  get:({sessionID:id})=>id==="unknown"?null:{id,parentID:id==="worker"?"root":undefined}
}})
for(const sessionID of ["root","worker","unknown"]){
  const user={role:"user",content:[{type:"text",text:"delegate tests"}]}
  for(const key of ["context","compaction","generate"]) await guarded[key]({sessionID,messages:[user]})
  if(user.content.length!==(sessionID==="root"?2:1)) throw Error(sessionID)
}
console.log(JSON.stringify(await Promise.all(tasks.map(async text=>{
  const user={role:"user",content:[{type:"text",text}]}
  for(const h of Object.values(hooks)) await h({messages:[user]})
  if(user.content.length>2 || user.content.at(-1).text!==text) throw Error("duplicate or modified")
  return user.content.length===2?user.content[0].text:""
}))))
"""
import sys
positional=[arg for arg in sys.argv[1:] if not arg.startswith("--")]
folder=Path(positional[0]) if positional else Path("adapters/opencode")
actual=json.loads(subprocess.check_output(["node","--input-type=module","-e",js,json.dumps(tasks)],cwd=folder))
assert actual==[route(task) for task in tasks]
print(len(tasks),"cross-host checks passed")

# Missing host surface must be loud exactly once, not silent.
loud_js="""
import plugin from './index.js'
await plugin.setup({client:{}})
await plugin.setup({client:{}})
"""
loud=subprocess.run(["node","--input-type=module","-e",loud_js],cwd=folder,capture_output=True,text=True)
assert loud.returncode==0,loud.stderr
assert loud.stderr.count("host plugin surface unavailable")==1,loud.stderr
print("missing-surface warning verified (once)")

# Stale cards must reload when cards.json changes on disk (e.g. after a
# plugin update mid-session); exercised in a disposable copy.
import tempfile, shutil, time
with tempfile.TemporaryDirectory() as tmp:
    for name in ("index.js","routes.json","cards.json"):
        shutil.copyfile(Path(folder)/name,Path(tmp)/name)
    stale_js="""
import {route} from './index.js'
const task="fix failing tests"
const before=route(task)
import {readFileSync,writeFileSync,utimesSync} from 'node:fs'
const path=new URL('./cards.json',import.meta.url)
const data=JSON.parse(readFileSync(path,'utf8'))
data['systematic-debugging'].short="STALE-RELOAD-MARKER."
writeFileSync(path,JSON.stringify(data))
const future=new Date(Date.now()+5000)
utimesSync(path,future,future)
const after=route(task)
console.log(JSON.stringify({before,after}))
"""
    out=json.loads(subprocess.check_output(["node","--input-type=module","-e",stale_js],cwd=tmp))
    assert "STALE-RELOAD-MARKER." in out["after"],out
    assert "STALE-RELOAD-MARKER." not in out["before"],out
print("stale-card reload verified")

if "--host" in sys.argv:
    # Real-host smoke (opt-in, one small model call): proves the installed
    # opencode binary still exposes skill.transform/session.hook. Asserts
    # surface compatibility only, never model answer quality.
    with tempfile.TemporaryDirectory() as tmp:
        plug=Path(tmp)/"config"/"plugins"/"tinypowers"
        plug.mkdir(parents=True)
        for name in ("index.js","routes.json","cards.json","package.json"):
            shutil.copyfile(Path(folder)/name,plug/name)
        shutil.copytree(Path(folder).parent.parent/"skills",plug/"skills")
        project=Path(tmp)/"project"; project.mkdir()
        (project/"sample.py").write_text("def f(x):\n    return x+1\n",encoding="utf8")
        env=dict(os.environ,OPENCODE_CONFIG_DIR=str(Path(tmp)/"config"))
        r=subprocess.run(["opencode","run","fix failing tests in sample.py"],cwd=project,env=env,capture_output=True,text=True,timeout=300)
        combined=r.stdout+r.stderr
        assert "host plugin surface unavailable" not in combined,combined[-2000:]
        assert "Tinypowers failed" not in combined,combined[-2000:]
        assert r.returncode==0,combined[-2000:]
        print("real-host smoke passed (opencode run, surface compat only)")
