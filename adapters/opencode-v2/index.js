// OpenCode v2 compatibility shim for universal-router.
// One binary plus one skill: this file only registers universal-router/SKILL.md
// and, when the binary is present, injects a routed hint. It never throws into
// the host and never mutates host-owned inputs.

import { spawnSync } from 'node:child_process';
import { readFileSync, statSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(HERE, '..', '..');
const SKILL_PATH = path.join(REPO_ROOT, 'universal-router', 'SKILL.md');
const BIN_NAME = 'universal-router';

function truthy(v) {
  return ['1', 'true', 'yes', 'on'].includes(String(v ?? '').trim().toLowerCase());
}

function isOff(env) {
  const e = env || {};
  return truthy(e.UNIVERSAL_ROUTER_OFF) || truthy(e.TINYPOWERS_OFF);
}

function isFile(p) {
  try {
    return !!p && statSync(p).isFile();
  } catch {
    return false;
  }
}

export function resolveBinary(env = process.env, roots = [REPO_ROOT]) {
  try {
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

function loadSkill() {
  try {
    const content = readFileSync(SKILL_PATH, 'utf8');
    const m = /^description:\s*(.+)$/m.exec(content);
    return {
      name: 'universal-router',
      description: m ? m[1].trim() : 'Route tasks through the universal-router binary.',
      path: SKILL_PATH,
      content,
    };
  } catch {
    return null;
  }
}

function skillEntry(skill) {
  return {
    name: 'universal-router',
    id: 'universal-router',
    description: skill.description,
    path: skill.path,
    content: skill.content,
  };
}

// Read-only transform: returns new values, never edits the input or its items.
export function makeSkillTransform(skill) {
  return function transform(input) {
    try {
      if (!skill) return input;
      const entry = skillEntry(skill);
      if (Array.isArray(input)) {
        const out = input
          .filter((s) => !(s && (s.id === 'universal-router' || s.name === 'universal-router')))
          .map((s) => (s && typeof s === 'object' ? { ...s } : s));
        out.push(entry);
        return out;
      }
      if (input && typeof input === 'object' && Array.isArray(input.skills)) {
        return { ...input, skills: transform(input.skills) };
      }
      if (input && typeof input === 'object') {
        if (typeof input.name === 'string' || typeof input.id === 'string') {
          if (input.name === 'universal-router' || input.id === 'universal-router') {
            return { ...input, ...entry };
          }
          return input;
        }
        const existing = input['universal-router'];
        if (existing && typeof existing === 'object') {
          return { ...input, 'universal-router': { ...existing, ...entry } };
        }
        return { ...input, 'universal-router': entry };
      }
      if (typeof input === 'string' && /^name:\s*universal-router\b/m.test(input)) {
        return skill.content;
      }
      return input;
    } catch {
      return input;
    }
  };
}

function quoteCmd(bin) {
  return /\s/.test(bin) ? '"' + bin + '"' : bin;
}

// Run the binary with the task on stdin. Returns '' for any non-route outcome.
export function hintForTask(task, opts = {}) {
  try {
    const env = opts.env || process.env;
    if (isOff(env)) return '';
    const text = typeof task === 'string' ? task : '';
    if (!text.trim()) return '';
    const binary = 'binary' in opts ? opts.binary : resolveBinary(env);
    if (!binary) return '';
    const win = process.platform === 'win32';
    const r = spawnSync(win ? quoteCmd(binary) : binary, [], {
      input: text,
      encoding: 'utf8',
      timeout: opts.timeout ?? 4000,
      windowsHide: true,
      shell: win,
      env,
      maxBuffer: 1 << 20,
    });
    if (r.error || r.status !== 0) return '';
    const out = String(r.stdout || '').trim();
    return out;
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

function setup(ctx) {
  const safe = (fn) => {
    try {
      fn();
    } catch {}
  };
  safe(() => {
    const env = ctx && typeof ctx === 'object' && ctx.env && typeof ctx.env === 'object' ? ctx.env : process.env;
    safe(() => {
      const skill = loadSkill();
      const transform = ctx?.skill?.transform;
      if (skill && typeof transform === 'function') transform(makeSkillTransform(skill));
    });
    safe(() => {
      if (isOff(env)) return;
      const hook = ctx?.session?.hook;
      if (typeof hook !== 'function') return;
      const handler = async (payload) => {
        try {
          const task = taskFrom(payload);
          if (!task) return undefined;
          return hintForTask(task, { env }) || undefined;
        } catch {
          return undefined;
        }
      };
      for (const ev of ['context', 'compaction', 'generate']) {
        try {
          hook(ev, handler);
          break;
        } catch {}
      }
    });
  });
}

export default { id: 'universal-router', setup };
