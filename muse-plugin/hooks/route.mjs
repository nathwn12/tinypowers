// Tiny Powers official Muse Code UserPromptSubmit hook.
// Thin adapter: asks the Go binary for one protocol v1 decision first
// (protocol/PROTOCOL.md). The generated rules.json port below is a frozen
// fallback used only when the binary is absent or its output is invalid;
// it is never expanded with new routing logic.
// Reads one JSON object on stdin, prints exactly one JSON object on stdout.
import { readFileSync, mkdirSync, writeFileSync, renameSync, unlinkSync, existsSync } from 'node:fs';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import os from 'node:os';
import path from 'node:path';

const data = JSON.parse(readFileSync(new URL('./rules.json', import.meta.url), 'utf8'));
const {
  baseDirective, directives, defaultAutonomy, offPattern, negatedPattern,
  actionPattern, rules, intents, procedures,
} = data;

// Go RE2 uses ASCII \s and \w; JS \s includes Unicode whitespace.
// Translate \s to the exact ASCII class so matches stay byte-for-byte aligned.
const goRe = (src, global = false) =>
  new RegExp(src
    .replace(/\[\\s\\S\]/g, '\\0')
    .replace(/\\s/g, '[\\t\\n\\f\\r ]')
    .replace(/\\0/g, '[\\s\\S]'), global ? 'igd' : 'id');

const byName = Object.fromEntries(rules.map(r => [r.skill, r.mode]));
const ruleByMode = Object.fromEntries(rules.map(r => [r.mode, r]));
const compiledIntents = intents.map(i => ({ key: i.key, re: goRe(i.pattern) }));
const filterRe = goRe(negatedPattern, true);
const filterTestRe = goRe(negatedPattern);
const offRe = goRe(offPattern);
const actionRe = goRe(actionPattern);

const trunc = (s, n) => [...s].slice(0, n).join('');
const runeLen = s => [...s].length;
const truthy = v => ['1', 'true', 'yes', 'on'].includes(String(v ?? '').trim().toLowerCase());

function offEnv(env) {
  return truthy(env.UNIVERSAL_ROUTER_OFF) || truthy(env.TINYPOWERS_OFF);
}

function selectMode(task, work = false) {
  if (offEnv(process.env) || !task.trim()) return '';
  if (runeLen(task) > 8192 && offRe.test(task)) return '';
  const kept = task.split('\n').filter(ln => !ln.startsWith('[Super Agency / auto]'));
  task = kept.join('\n');
  let worker = false;
  const nl = task.indexOf('\n');
  if (nl >= 0) {
    const header = task.slice(0, nl);
    if (header.startsWith('You are a single Muse worker managed by ') &&
        header.replace(/[ \t\n\f\r]+$/, '').endsWith('Report evidence and limitations.')) {
      worker = true;
      task = task.slice(nl + 1);
    }
  }
  const q = filterRe[Symbol.replace](trunc(task, 8192).toLowerCase(), ' ');
  for (const it of compiledIntents) {
    const loc = it.re.exec(q);
    if (!loc) continue;
    const match = q.slice(loc.index, loc.index + loc[0].length);
    if ((it.key === 'orchestrate' || it.key === 'workers') && (worker || filterTestRe.test(task))) continue;
    switch (it.key) {
      case 'off':
      case 'none':
        return '';
      case 'question':
        if (actionRe.test(q)) continue;
        return '';
      case 'named':
        return byName[match] || '';
      case 'explicit': {
        const fields = match.trim().split(/[ \t\n\f\r]+/);
        return fields[fields.length - 1] || '';
      }
      default:
        return it.key;
    }
  }
  return work ? 'act' : '';
}

function levelFor(task) {
  let lower = task.trim().toLowerCase();
  if (lower.startsWith('please ')) lower = lower.slice(7).trim();
  if (lower.startsWith('tinypowers checklist ') || lower.startsWith('universal-router checklist ')) return 'checklist';
  return 'short';
}

function procedure(name, level) {
  return procedures[name]?.[level] || '';
}

function routeText(task, work = false) {
  const mode = selectMode(task, work);
  if (!mode) return '';
  const r = ruleByMode[mode];
  if (!r) return '';
  const proc = procedure(r.skill, levelFor(task));
  return `[tiny-powers/${mode}] ${r.skill} | ${proc} ${baseDirective}`;
}

// Autonomy mode state (HOME/XDG-relative, never a hardcoded path).
const isRegexSpace = ch => ch === ' ' || ch === '\t' || ch === '\n' || ch === '\r' || ch === '\f';
const stripLeadingRegexSpace = s => { let i = 0; while (i < s.length && isRegexSpace(s[i])) i++; return s.slice(i); };
const allRegexSpace = s => [...s].every(isRegexSpace);
const prefixRunes = (s, n) => [...s].slice(0, n).join('');

function canonAutonomy(token) {
  let s = String(token ?? '').trim().toLowerCase();
  if (s.startsWith('mode ')) s = s.slice(5);
  s = s.trim();
  if (s.endsWith('mode')) s = s.trimEnd().slice(0, -4).trim();
  switch (s) {
    case 'human': case 'ask': return 'human';
    case 'agent': case 'auto': return 'agent';
    case 'ultra': case 'ultramode': case 'yolo': return 'ultra';
    default: return '';
  }
}

const directiveFor = a => directives[a] || directives[defaultAutonomy];
const validAutonomy = a => a === 'human' || a === 'agent' || a === 'ultra';

const bareModeRe = goRe('^\\s*(?:please\\s+)?(agent\\s+mode|human\\s+mode|auto\\s+mode|ask\\s+mode|ultra\\s+mode|ultramode|yolo\\s+mode)\\s*(?:[:.\\-]\\s*([\\s\\S]*))?$');
const bareUltraSpaceRe = goRe('^\\s*(?:please\\s+)?(ultra\\s+mode|ultramode|yolo\\s+mode)\\s+([\\s\\S]+)$');
const verbModeEndRe = goRe('^\\s*(?:please\\s+)?(?:use|switch\\s+to|enable|activate|enter|go\\s+to)\\s+(agent|human|auto|ask|ultra|ultramode|yolo)(?:\\s+mode)?\\s*$');
const verbModeWordRe = goRe('^\\s*(?:please\\s+)?(?:use|switch\\s+to|enable|activate|enter|go\\s+to)\\s+(agent|human|auto|ask|ultra|ultramode|yolo)\\s+mode(?:\\s*[:.\\-]\\s*|\\s+)([\\s\\S]+)$');
const verbModeSepRe = goRe('^\\s*(?:please\\s+)?(?:use|switch\\s+to|enable|activate|enter|go\\s+to)\\s+(agent|human|auto|ask|ultra|ultramode|yolo)\\s*[:.]\\s*([\\s\\S]+)$');
const valueModeRe = goRe('^\\s*mode\\s+(agent|human|ultra|ultramode)\\s*(?:[:.\\-]\\s*([\\s\\S]*))?$');

function detectModeSwitch(task) {
  const trimmed = stripLeadingRegexSpace(task);
  const head = prefixRunes(trimmed, 4096);
  const truncated = head.length < trimmed.length;
  for (const re of [bareModeRe, bareUltraSpaceRe, verbModeEndRe, verbModeWordRe, verbModeSepRe, valueModeRe]) {
    const m = re.exec(head);
    if (!m) continue;
    const canon = canonAutonomy(m[1]);
    if (!validAutonomy(canon)) continue;
    let rest = '';
    if (m[2] !== undefined) {
      // Exact group-2 start offset in head; rest comes from the full tail.
      rest = trimmed.slice(m.indices[2][0]).trim();
      return { autonomy: canon, rest };
    }
    if (!truncated) return { autonomy: canon, rest };
    const tail = stripLeadingRegexSpace(trimmed.slice(m[0].length));
    if (re === verbModeEndRe) {
      if (allRegexSpace(tail) || (tail.slice(0, 4).toLowerCase() === 'mode' && allRegexSpace(tail.slice(4)))) {
        return { autonomy: canon, rest };
      }
    } else if (allRegexSpace(tail)) {
      return { autonomy: canon, rest };
    } else if (tail[0] === ':' || tail[0] === '.' || tail[0] === '-') {
      return { autonomy: canon, rest: tail.slice(1).trim() };
    }
  }
  return null;
}

function statePath() {
  if (process.env.UNIVERSAL_ROUTER_STATE) return process.env.UNIVERSAL_ROUTER_STATE;
  let dir = process.env.XDG_CONFIG_HOME;
  if (!dir) dir = path.join(os.homedir(), '.config');
  return path.join(dir, 'universal-router', 'state.json');
}

function loadAutonomy() {
  try {
    const s = JSON.parse(readFileSync(statePath(), 'utf8'));
    const canon = canonAutonomy(s?.autonomy);
    return validAutonomy(canon) ? canon : defaultAutonomy;
  } catch {
    return defaultAutonomy;
  }
}

function saveAutonomy(a) {
  const p = statePath();
  if (!p) return false;
  try {
    mkdirSync(path.dirname(p), { recursive: true });
    const tmp = `${p}.tmp-${process.pid}-${Date.now()}`;
    const body = JSON.stringify({ autonomy: a, updated_at: new Date().toISOString() }, null, 2) + '\n';
    writeFileSync(tmp, body, { encoding: 'utf8', mode: 0o644 });
    try {
      renameSync(tmp, p);
    } catch {
      try { unlinkSync(p); } catch {}
      renameSync(tmp, p);
    }
    return true;
  } catch {
    return false;
  }
}

// Binary-first path. Returns a context string (possibly '' for a valid
// no-route decision), or null when the binary is absent/invalid and the
// frozen fallback below must answer instead.
function binaryContextFor(task) {
  try {
    const exeName = process.platform === 'win32' ? 'tinypowers.exe' : 'tinypowers';
    let bin = process.env.TINYPOWERS_BIN || '';
    if (!bin) {
      const rel = fileURLToPath(new URL('../../' + exeName, import.meta.url));
      if (existsSync(rel)) bin = rel;
    }
    const r = spawnSync(bin || exeName, ['--json'], {
      input: task, encoding: 'utf8', timeout: 3500, windowsHide: true, maxBuffer: 65536,
    });
    if (r.error) return null;
    if (r.status === 3) return '';
    if (r.status !== 0) return null;
    const d = JSON.parse(String(r.stdout ?? '').trim());
    if (!d || typeof d !== 'object' || d.schema_version !== 1) return null;
    const autonomyLine = (a, directive) => `Autonomy: ${a} mode. ${directive}`;
    if (typeof d.route_mode === 'string') {
      if (!/^[a-z]+$/.test(d.route_mode) || !/^[a-z][a-z-]+$/.test(d.skill ?? '')) return null;
      if (typeof d.procedure !== 'string' || !d.procedure.trim() || d.procedure.length > 8192) return null;
      if (!validAutonomy(d.autonomy) || typeof d.directive !== 'string' || !d.directive) return null;
      const base = typeof d.base === 'string' && d.base.trim() ? ` ${d.base.trim()}` : '';
      const hint = `[tiny-powers/${d.route_mode}] ${d.skill} | ${d.procedure.trim()}${base}`;
      return `${hint}\n${autonomyLine(d.autonomy, d.directive)}`;
    }
    if (typeof d.switched === 'string') {
      if (!validAutonomy(d.switched) || typeof d.directive !== 'string' || !d.directive) return null;
      return autonomyLine(d.switched, d.directive);
    }
    return null;
  } catch {
    return null;
  }
}

function contextFor(payload) {
  if (!payload || typeof payload !== 'object' || Array.isArray(payload)) return '';
  if (payload.hook_event_name && payload.hook_event_name !== 'UserPromptSubmit') return '';
  const task = payload.prompt;
  if (typeof task !== 'string' || !task.trim()) return '';
  if (offEnv(process.env)) return '';
  const fromBinary = binaryContextFor(task);
  if (fromBinary !== null) return fromBinary;
  let switched = '';
  let requested = '';
  let current = task;
  const sw = detectModeSwitch(current);
  if (sw) {
    if (saveAutonomy(sw.autonomy)) switched = sw.autonomy;
    else requested = sw.autonomy;
    if (!sw.rest.trim()) {
      const a = sw.autonomy;
      return `Autonomy: ${a} mode. ${directiveFor(a)}`;
    }
    current = sw.rest;
  }
  const autonomy = requested || loadAutonomy();
  const hint = routeText(current, false);
  const line = `Autonomy: ${autonomy} mode. ${directiveFor(autonomy)}`;
  return hint ? `${hint}\n${line}` : (switched ? line : '');
}

async function drainStdin() {
  const chunks = [];
  for await (const chunk of process.stdin) chunks.push(chunk);
  return Buffer.concat(chunks).toString('utf8');
}

function emit(context) {
  process.stdout.write(JSON.stringify({
    hookSpecificOutput: {
      hookEventName: 'UserPromptSubmit',
      additionalContext: context,
    },
  }) + '\n');
}

const raw = await drainStdin();
let context = '';
try {
  context = contextFor(JSON.parse(raw));
} catch {
  context = '';
}
emit(context);
process.exit(0);