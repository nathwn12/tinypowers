// OpenCode v2 compatibility shim for tinypowers.
// One binary plus one skill: this file registers the tiny-powers skill
// through ctx.skill.transform and, when the tinypowers binary is present,
// pushes a routed hint onto the request system parts via ctx.session.hook.
// It never throws into the host and never mutates host-owned inputs.

import { spawnSync } from 'node:child_process';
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
export function buildBinary(env = process.env, roots = [REPO_ROOT]) {
  for (const root of roots) {
    if (!isFile(path.join(root, 'go.mod'))) continue;
    const target = path.join(root, BIN_NAME + (process.platform === 'win32' ? '.exe' : ''));
    const r = spawnGoSync('go', ['build', '-o', target, '.'], {
      cwd: root, encoding: 'utf8', timeout: 120000, windowsHide: true, env,
    });
    if (!r.error && r.status === 0 && isFile(target)) return target;
  }
  return null;
}

export function resolveBinary(env = process.env, roots = [REPO_ROOT]) {
  try {
    const explicit = env?.TINYPOWERS_BIN || env?.TINYPOWERS_PATH;
    if (explicit) return isFile(explicit) ? explicit : null;
    for (const root of roots) {
      for (const ext of ['', '.exe']) {
        const c = path.join(root, BIN_NAME + ext);
        if (isFile(c)) return c;
      }
    }
    const rawPath = env?.PATH ?? env?.Path ?? '';
    const dirs = String(rawPath)
      .split(path.delimiter)
      .map((d) => d.trim().replace(/^"|"$/g, ''))
      .filter(Boolean);
    const exts = process.platform === 'win32' ? ['.exe', '.cmd', '.bat', ''] : ['', '.exe'];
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

// Run the binary with the task on stdin. '' means no hint: any non-route
// outcome, OFF env, or a missing binary.
export function hintForTask(task, opts = {}) {
  try {
    const env = opts.env || process.env;
    if (isOff(env)) return '';
    const text = typeof task === 'string' ? task : '';
    if (!text.trim()) return '';
    const binary = 'binary' in opts ? opts.binary : resolveBinary(env);
    if (!binary) return '';
    const win = process.platform === 'win32';
    const r = spawnSync(win ? '"' + binary + '"' : binary, [], {
      input: text,
      encoding: 'utf8',
      timeout: opts.timeout ?? 4000,
      windowsHide: true,
      shell: win,
      env,
      maxBuffer: 1 << 20,
    });
    if (r.error || r.status !== 0) return '';
    return String(r.stdout || '').trim();
  } catch {
    return '';
  }
}

function taskFrom(payload) {
  try {
    if (typeof payload === 'string') return payload;
    if (!payload || typeof payload !== 'object') return '';
    for (const k of ['task', 'prompt', 'text', 'message', 'input', 'content', 'userMessage']) {
      const v = payload[k];
      if (typeof v === 'string' && v.trim()) return v;
      if (v && typeof v === 'object' && typeof v.content === 'string' && v.content.trim()) return v.content;
    }
    const msgs = payload.messages;
    if (Array.isArray(msgs)) {
      for (let i = msgs.length - 1; i >= 0; i--) {
        const m = msgs[i];
        if (!m || typeof m !== 'object') continue;
        const role = m.role || m.type;
        if (role && role !== 'user') continue;
        let c = '';
        if (typeof m.content === 'string') c = m.content;
        else if (typeof m.text === 'string') c = m.text;
        else if (Array.isArray(m.content)) {
          c = m.content.map((p) => (typeof p === 'string' ? p : p && typeof p.text === 'string' ? p.text : '')).join('\n');
        }
        if (c.trim()) return c;
      }
    }
  } catch {}
  return '';
}

function reject(promise) {
  try {
    if (promise && typeof promise.then === 'function') promise.then(undefined, () => {});
  } catch {}
}

// ctx.skill.transform(cb) hands an editor that the callback mutates in place.
export function registerSkill(ctx) {
  try {
    const transform = ctx?.skill?.transform;
    if (typeof transform !== 'function') return false;
    const skill = loadSkill();
    if (!skill) return false;
    reject(
      transform((editor) => {
        try {
          if (!editor || typeof editor.get !== 'function' || typeof editor.add !== 'function') return;
          if (editor.get(SKILL_ID)) return;
          const listed = typeof editor.list === 'function' ? editor.list() : [];
          if (Array.isArray(listed) && listed.some((s) => s && (s.id === SKILL_ID || s.name === SKILL_ID))) return;
          editor.add({ ...skill });
        } catch {}
      })
    );
    return true;
  } catch {
    return false;
  }
}

// ctx.session.hook(name, cb) hands a mutable request; push a text part on system.
export function registerHook(ctx, env, opts = {}) {
  try {
    if (isOff(env)) return false;
    const hook = ctx?.session?.hook;
    if (typeof hook !== 'function') return false;
    const binary = 'binary' in opts ? opts.binary : resolveBinary(env);
    if (!binary) return false;
    reject(
      hook('context', async (input) => {
        try {
          if (!input || !Array.isArray(input.system)) return;
          const hint = hintForTask(taskFrom(input), { env, binary });
          if (!hint) return;
          input.system.push({ type: 'text', text: hint });
        } catch {}
      })
    );
    return true;
  } catch {
    return false;
  }
}

async function setup(ctx) {
  const env = ctx && typeof ctx === 'object' && ctx.env && typeof ctx.env === 'object' ? ctx.env : process.env;
  registerSkill(ctx);
  if (!isOff(env) && !resolveBinary(env)) buildBinary(env);
  registerHook(ctx, env);
}

export default { id: 'tiny-powers', setup };
