import { readFileSync } from 'node:fs'
const {base,rules}=JSON.parse(readFileSync(new URL('./routes.json',import.meta.url),'utf8'))
const matches=Object.entries(rules).map(([key,[pattern]])=>[key,new RegExp("\\b(?:"+pattern+")\\b","i")])
const explicit=new RegExp("\\btinypowers\\s+("+Object.keys(rules).join("|")+")\\b","i")

export function route(task){
  const q=task.slice(0,8192).toLowerCase()
  if(process.env.TINYPOWERS_OFF==="1" || /\b(skip|disable|no|without) tinypowers\b/.test(q)) return ""
  if(!q.includes("tinypowers") && /^\s*(what (is|are|does)|explain|define|why is|how (do i|does))\b/.test(q) && !/\b(and|then) (fix|implement|add|build|change)\b/.test(q)) return ""
  const key=explicit.exec(q)?.[1] || matches.find(([,re])=>re.test(q))?.[0] || (q.includes("tinypowers")?"act":null)
  if(!key) return ""
  return "[tinypowers/"+key+"] "+(rules[key]?.[1]??"Inspect context and execute the requested outcome.")+" "+base
}

export function inject(event){
  const user=event.messages?.findLast(m=>m.role==="user")
  if(!Array.isArray(user?.content)) return
  const text=user.content.filter(p=>p.type==="text" && typeof p.text==="string").map(p=>p.text).join("\n")
  if(text.includes("[tinypowers/")) return
  const hint=route(text)
  if(hint) user.content.unshift({type:"text",text:hint})
}

export default {id:"tinypowers",async setup(ctx){
  for(const name of ["context","generate"]) await ctx.session.hook(name,inject)
}}
