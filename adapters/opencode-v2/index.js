// OpenCode v2 compatibility shim for tinypowers.
// One binary plus one skill: this file registers the tiny-powers skill
// through ctx.skill.transform and, when the tinypowers binary is present,
// pushes a routed hint onto the request system parts via ctx.session.hook.
// Only the request system array is extended.

import { createHash } from 'node:crypto';
import { execFile } from 'node:child_process';
import { readFileSync, statSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(HERE, '..', '..');
const SKILL_PATH = path.join(REPO_ROOT, 'tiny-powers', 'SKILL.md');
const BIN_NAME = 'tinypowers';
const SKILL_ID = 'tiny-powers';

function truthy(v) {
  return ['1', 'true', 'yes', 'on'].includes(String(v ?? '').trim().toLowerCase());
}

export function isOff(env) {
  const e = env || {};
  return truthy(e.UNIVERSAL_ROUTER_OFF) || truthy(e.TINYPOWERS_OFF) || truthy(e.TINY_POWERS_OFF);
}

function isFile(p) {
  try {
    return !!p && statSync(p).isFile();
  } catch {
    return false;
  }
}

// Build the binary from source once when a git install has no prebuilt exe.
export async function buildBinary(env = process.env, roots = [REPO_ROOT]) {
  for (const root of roots) {
    if (!isFile(path.join(root, 'go.mod'))) continue;
    const target = path.join(root, BIN_NAME + (process.platform === 'win32' ? '.exe' : ''));
    try {
      await run('go', ['build', '-o', target, '.'], '', env, 120000, root);
      if (isFile(target)) return target;
    } catch {}
  }
  return null;
}

export function resolveBinary(env = process.env, roots = [REPO_ROOT]) {
  try {
    const explicit = env?.TINYPOWERS_BIN || env?.TINYPOWERS_PATH;
    if (explicit) return isFile(explicit) ? explicit : null;
    for (const root of roots) {
      for (const ext of (process.platform === 'win32' ? ['.exe'] : [''])) {
        const c = path.join(root, BIN_NAME + ext);
        if (isFile(c)) return c;
      }
    }
    const rawPath = env?.PATH ?? env?.Path ?? '';
    const dirs = String(rawPath)
      .split(path.delimiter)
      .map((d) => d.trim().replace(/^"|"$/g, ''))
      .filter(Boolean);
    const exts = process.platform === 'win32' ? ['.exe'] : ['', '.exe'];
    for (const d of dirs) {
      for (const ext of exts) {
        const c = path.join(d, BIN_NAME + ext);
        if (isFile(c)) return c;
      }
    }
  } catch {}
  return null;
}

// Skill.Info shape: { id, name, description?, path (absolute), content }.
export function loadSkill() {
  try {
    const content = readFileSync(SKILL_PATH, 'utf8');
    const m = /^description:\s*(.+)$/m.exec(content);
    return {
      id: SKILL_ID,
      name: SKILL_ID,
      description: m ? m[1].trim() : 'Route tasks through the tinypowers binary.',
      path: SKILL_PATH,
      content,
    };
  } catch {
    return null;
  }
}

function run(file, args, input, env, timeout, cwd) {
  return new Promise((resolve, reject) => {
    const child = execFile(file, args, {
      cwd, env, timeout, windowsHide: true, maxBuffer: 32768, killSignal: 'SIGKILL',
    }, (error, stdout) => error ? reject(error) : resolve(stdout));
    child.stdin?.on('error', reject);
    child.stdin?.end(input);
  });
}

// --json asks the Go core for one protocol v1 decision (procedure tier
// included); this adapter only validates it and formats the hint line.
// Invalid, empty, or timed-out output is a silent no-op.
export async function hintForTask(task, opts = {}) {
  try {
    const env = opts.env ?? process.env;
    if (isOff(env) || typeof task !== 'string' || !task.trim() || task.length > 65536) return '';
    const binary = 'binary' in opts ? opts.binary : resolveBinary(env);
    if (!binary) return '';
    const stdout = await run(binary, ['--json'], task, env, opts.timeout ?? 750);
    const d = JSON.parse(stdout);
    if (d.schema_version !== 1) return '';
    const { route_mode: mode, skill, procedure, base } = d;
    if (!/^[a-z]+$/.test(mode ?? '') || !/^[a-z][a-z-]+$/.test(skill ?? '')) return '';
    if (typeof procedure !== 'string' || !procedure.trim() || procedure.length > 8192) return '';
    const tail = typeof base === 'string' && base.trim() ? ` ${base.trim()}` : '';
    return `[tiny-powers/${mode}] ${skill} | ${procedure.trim()}${tail}`;
  } catch { return ''; }
}

function taskFrom({ messages }) {
  const content = messages?.findLast(m => m?.role === 'user')?.content;
  if (typeof content === 'string') return content.trim();
  if (!Array.isArray(content)) return '';
  return content.filter(p => p?.type === 'text' && typeof p.text === 'string')
    .map(p => p.text).join('\n').trim();
}

export async function registerSkill(ctx) {
  try {
    const skill = loadSkill();
    if (!skill) return false;
    skill.description = 'Explain TinyPowers routing, skill procedures, installation or autonomy settings.';
    await ctx.skill.transform(editor => {
      try {
        if (editor.get(SKILL_ID) || editor.list?.().some(s => s.name === SKILL_ID)) return;
        editor.add({ ...skill });
      } catch {}
    });
    return true;
  } catch { return false; }
}

export async function registerHook(ctx, env, opts = {}) {
  try {
    if (isOff(env) || typeof ctx?.session?.hook !== 'function') return false;
    let binary = 'binary' in opts ? opts.binary : resolveBinary(env);
    if (!binary) {
      if ('binary' in opts || env.TINYPOWERS_BIN || env.TINYPOWERS_PATH) return false;
      buildBinary(env).then(result => { binary = result; }).catch(() => {});
    }
    const recent = new Map();
    await ctx.session.hook('context', async input => {
      try {
        if (!binary || isOff(env) || !Array.isArray(input?.system)) return;
        const task = taskFrom(input);
        if (!task || task.length > 65536) return;
        const key = input.sessionID ?? '';
        const hash = createHash('sha256').update(task).digest('hex');
        let entry = recent.get(key);
        if (entry?.hash !== hash || entry.until < Date.now()) {
          entry = { hash, until: Date.now() + 60000, result: hintForTask(task, { env, binary }) };
          recent.set(key, entry);
          if (recent.size > 64) recent.delete(recent.keys().next().value);
        }
        const text = await entry.result;
        if (!text) entry.until = Math.min(entry.until, Date.now() + 3000);
        if (text && !input.system.some(p => p?.text === text)) input.system.push({ type: 'text', text });
      } catch {}
    });
    return true;
  } catch { return false; }
}

async function setup(ctx) {
  const env = ctx?.env ?? process.env;
  await Promise.all([registerSkill(ctx), registerHook(ctx, env)]);
}

export default { id: 'tiny-powers', setup };