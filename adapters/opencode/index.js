import { fileURLToPath } from 'node:url'
import { existsSync, readFileSync } from 'node:fs'
const {base,rules,negated}=JSON.parse(readFileSync(new URL('./routes.json',import.meta.url),'utf8'))
const skillsRoot=new URL(existsSync(new URL('./skills',import.meta.url))?'./skills/':'../../skills/',import.meta.url)
const byName=new Map(Object.entries(rules).map(([mode,[,name]])=>[name,mode]))
const named=new RegExp("\\b("+[...byName.keys()].join("|")+")\\b","i")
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
      // descriptions survive parsing. Newlines collapse to spaces — good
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
const matches=Object.entries(rules).map(([key,[pattern]])=>[key,new RegExp("\\b(?:"+pattern+")\\b","i")])
const explicit=new RegExp("\\btinypowers\\s+("+Object.keys(rules).join("|")+")\\b","i")

export function route(task){
  let q=task.slice(0,8192).toLowerCase()
  if(process.env.TINYPOWERS_OFF==="1" || /\b(skip|disable|no|without) tinypowers\b/.test(q)) return ""
  q=q.replace(ignored," ")
  const selected=byName.get(named.exec(q)?.[1])
  if(!selected && !q.includes("tinypowers") && /^\s*(what (is|are|does)|explain|define|why is|how (do i|does))\b/.test(q) && !/\b(and|then) (fix|implement|add|build|change)\b/.test(q)) return ""
  const key=selected || explicit.exec(q)?.[1] || matches.find(([,re])=>re.test(q))?.[0] || (q.includes("tinypowers")?"act":null)
  if(!key) return ""
  const name=rules[key][1]
  const card=readSkill(name).content.split("## Tinypowers\n\n")[1].split("\n\n")[0]
  return "[tinypowers/"+key+"] "+name+" | "+card+" "+base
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
  for(const name of ["context","generate"]) await ctx.session.hook(name,inject)
}}
