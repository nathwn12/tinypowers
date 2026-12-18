import json,subprocess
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
folder=Path(sys.argv[1]) if len(sys.argv)>1 else Path("adapters/opencode")
actual=json.loads(subprocess.check_output(["node","--input-type=module","-e",js,json.dumps(tasks)],cwd=folder))
assert actual==[route(task) for task in tasks]
print(len(tasks),"cross-host checks passed")
