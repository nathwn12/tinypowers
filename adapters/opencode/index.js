import { fileURLToPath } from 'node:url'
import { existsSync, readFileSync } from 'node:fs'
const {base,names,negated,intents,followup}=JSON.parse(readFileSync(new URL('./routes.json',import.meta.url),'utf8'))
const skillsRoot=new URL(existsSync(new URL('./skills',import.meta.url))?'./skills/':'../../skills/',import.meta.url)
const byName=new Map(Object.entries(names).map(([mode,name])=>[name,mode]))
const extractAndStripFrontmatter = (content) => {
  const match = content.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n?([\s\S]*)$/);
  if (!match) return { frontmatter: {}, content };

  const frontmatterStr = match[1];
  const body = match[2];
  const frontmatter = {};
  let lastKey = null;

  for (const rawLine of frontmatterStr.split('\n')) {
    const line = rawLine.replace(/\r$/, '');
    const colonIdx = line.indexOf(':');
    if (colonIdx > 0 && !/^\s/.test(line)) {
      const key = line.slice(0, colonIdx).trim();
      const value = line.slice(colonIdx + 1).trim();
      // Block scalar markers (>, |, optionally with +/- chomping) carry no
      // value themselves; the indented lines that follow do.
      frontmatter[key] = /^(>[+-]?|\|[+-]?)$/.test(value) ? '' : value;
      lastKey = key;
    } else if (lastKey !== null && line.trim() !== '') {
      // Continuation of a multi-line value: append rather than drop so long
      // descriptions survive parsing. Newlines collapse to spaces â€” good
      // enough for the single-line name/description fields consumed here.
      frontmatter[lastKey] = `${frontmatter[lastKey]} ${line.trim()}`.trim();
    }
  }

  // A quoted value may close on a continuation line, so unquote only once
  // the value is fully assembled: strip exactly one matching surrounding
  // pair and leave unbalanced quotes alone.
  for (const key of Object.keys(frontmatter)) {
    frontmatter[key] = frontmatter[key].replace(/^(["'])([\s\S]*)\1$/, '$2');
  }

  return { frontmatter, content: body };
};
function readSkill(name){
  const path=fileURLToPath(new URL(name+'/SKILL.md', skillsRoot))
  const doc=readFileSync(path,'utf8').replace(/\r\n/g,'\n')
  const {frontmatter,content}=extractAndStripFrontmatter(doc)
  return {id:name,name,description:frontmatter.description,path,content}
}
const ignored=new RegExp(negated,"gi")
const matches=intents.map(([mode,pattern])=>[mode,new RegExp(pattern,"i")])
const action=new RegExp(followup,'i')
const cards=new Map()
function cardFor(name,task){
  if(task.trim().toLowerCase().startsWith("tinypowers checklist "))
    return readSkill(name).content.split("## Quick checklist\n\n")[1].split("\n\n")[0]
  if(!cards.has(name)) cards.set(name,readSkill(name).content.split("## Tinypowers\n\n")[1].split("\n\n")[0])
  return cards.get(name)
}
function select(q){
  for(const [mode,re] of matches){
    const hit=re.exec(q)
    if(!hit) continue
    if(mode==="off" || mode==="none") return
    if(mode==="question"){
      if(action.test(q)) continue
      return
    }
    if(mode==="named") return byName.get(hit[0])
    if(mode==="explicit") return hit[0].split(/\s+/).at(-1)
    return mode
  }
}
export function route(task){
  if(process.env.TINYPOWERS_OFF==="1") return ""
  const q=task.slice(0,8192)
  const key=select(q.toLowerCase().replace(ignored," "))
  if(!key) return ""
  const name=names[key]
  return "[tinypowers/"+key+"] "+name+" | "+cardFor(name,q)+" "+base
}

export function inject(event){
  const user=event.messages?.findLast(m=>m.role==="user")
  if(!Array.isArray(user?.content)) return
  const text=user.content.filter(p=>p.type==="text" && typeof p.text==="string").map(p=>p.text).join("\n")
  if(text.includes("[tinypowers/")) return
  let hint
  try { hint=route(text) } catch(error){ console.error("Tinypowers routing failed",error.message); return }
  if(hint) user.content.unshift({type:"text",text:hint})
}

export default {id:"tinypowers",async setup(ctx){
  // Legacy loaders also inspect the default export. V1 uses the named plugin.
  if(typeof ctx?.skill?.transform!=="function" || typeof ctx?.session?.hook!=="function") return
  cards.clear()
  const catalog=[]
  for(const name of byName.keys()){
    try { catalog.push(readSkill(name)) }
    catch(error){ console.error("Tinypowers failed to load",name,error.message) }
  }
  await ctx.skill.transform(draft=>{
    for(const skill of catalog){
      try { draft.add(skill) }
      catch(error){ console.error("Tinypowers rejected",skill.id,error.message) }
    }
  })
  const children=new Map()
  async function onPrompt(event){
    const sessionID=event.sessionID
    if(event.parentID) return
    if(sessionID && typeof ctx.session.get==="function"){
      if(!children.has(sessionID)){
        // Never restart a controller workflow in an unclassified worker.
        let record
        try { record=await ctx.session.get({sessionID}) } catch { return }
        const session=record?.data ?? record
        if(record?.error || session?.id!==sessionID) return
        if(children.size>=256) children.delete(children.keys().next().value)
        children.set(sessionID,Boolean(session.parentID))
      }
      if(children.get(sessionID)) return
    }
    inject(event)
  }
  for(const name of ["context","compaction","generate"]) await ctx.session.hook(name,onPrompt)
}}
