import test from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, writeFileSync, rmSync, readFileSync, chmodSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import plugin, { hintForTask } from './index.js';

const here = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(here, '..', '..');
const skillPath = path.join(repoRoot, 'universal-router', 'SKILL.md');

function makeFakeBin() {
  const dir = mkdtempSync(path.join(os.tmpdir(), 'ur-shim-'));
  const js = path.join(dir, 'fake.js');
  writeFileSync(
    js,
    "let s='';process.stdin.on('data',d=>s+=d);process.stdin.on('end',()=>{if(/flaky/i.test(s)){process.stdout.write('[universal-router/debug] systematic-debugging | fake procedure step\\nAutonomy: agent mode. fake\\n');process.exit(0);}process.exit(3);});\n"
  );
  if (process.platform === 'win32') {
    writeFileSync(path.join(dir, 'universal-router.cmd'), '@echo off\r\n"' + process.execPath + '" "' + js + '" %*\r\n');
  } else {
    const sh = path.join(dir, 'universal-router');
    writeFileSync(sh, '#!/bin/sh\nexec "' + process.execPath + '" "' + js + '" "$@"\n');
    chmodSync(sh, 0o755);
  }
  return dir;
}

function makeCtx(env) {
  const state = { transforms: [], hooks: {} };
  const ctx = {
    env,
    skill: { transform: (fn) => state.transforms.push(fn) },
    session: { hook: (name, fn) => { state.hooks[name] = fn; } },
  };
  return { ctx, state };
}

test('registers universal-router/SKILL.md without mutating host skills', () => {
  const { ctx, state } = makeCtx({ PATH: '' });
  plugin.setup(ctx);
  assert.equal(state.transforms.length, 1);
  const other = { name: 'other', path: '/host/skills/other/SKILL.md', content: 'other' };
  const input = [other];
  const before = JSON.stringify(input);
  const out = state.transforms[0](input);
  assert.equal(JSON.stringify(input), before);
  assert.equal(other.path, '/host/skills/other/SKILL.md');
  const registered = out.find((s) => s.name === 'universal-router');
  assert.ok(registered);
  assert.equal(registered.path, skillPath);
  assert.equal(registered.content, readFileSync(skillPath, 'utf8'));
  const kept = out.find((s) => s.name === 'other');
  assert.equal(kept.path, other.path);
  const map = state.transforms[0]({ other: { name: 'other', path: '/host/other.md' } });
  assert.ok(map['universal-router']);
  assert.equal(map.other.path, '/host/other.md');
});

test('injects routed hint for a routable task', async () => {
  const fakeDir = makeFakeBin();
  try {
    const env = { ...process.env, PATH: fakeDir + path.delimiter + (process.env.PATH || '') };
    const { ctx, state } = makeCtx(env);
    plugin.setup(ctx);
    const hook = state.hooks.context || state.hooks.compaction || state.hooks.generate;
    assert.equal(typeof hook, 'function');
    const hint = await hook({ task: 'fix a flaky test' });
    assert.match(hint, /^\[universal-router\/debug\] systematic-debugging \| fake procedure step/);
    const fromMessages = await hook({ messages: [{ role: 'user', content: 'fix a flaky test' }] });
    assert.match(fromMessages, /^\[universal-router\/debug\]/);
  } finally {
    rmSync(fakeDir, { recursive: true, force: true });
  }
});

test('stays silent for no-route, off env, and missing binary', async () => {
  const fakeDir = makeFakeBin();
  try {
    const env = { ...process.env, PATH: fakeDir + path.delimiter + (process.env.PATH || '') };
    const { ctx, state } = makeCtx(env);
    plugin.setup(ctx);
    const hook = state.hooks.context || state.hooks.compaction || state.hooks.generate;
    assert.equal(await hook({ task: 'tell me a story about clouds' }), undefined);

    const off = makeCtx({ ...env, UNIVERSAL_ROUTER_OFF: 'true' });
    plugin.setup(off.ctx);
    assert.equal(Object.keys(off.state.hooks).length, 0);

    const missing = makeCtx({ PATH: '' });
    plugin.setup(missing.ctx);
    const mh = missing.state.hooks.context || missing.state.hooks.compaction || missing.state.hooks.generate;
    assert.equal(await mh({ task: 'fix a flaky test' }), undefined);
    assert.equal(hintForTask('fix a flaky test', { env: { PATH: '' }, binary: null }), '');
  } finally {
    rmSync(fakeDir, { recursive: true, force: true });
  }
});

test('never throws on partial or malformed ctx', () => {
  const bad = [
    undefined,
    null,
    {},
    { skill: {} },
    { session: {} },
    { skill: { transform: 'nope' }, session: { hook: 42 } },
    { skill: { transform: () => { throw new Error('transform boom'); } } },
    { session: { hook: () => { throw new Error('hook boom'); } } },
    { get skill() { throw new Error('getter boom'); } },
  ];
  for (const ctx of bad) {
    assert.doesNotThrow(() => plugin.setup(ctx));
    assert.doesNotThrow(() => plugin.setup(ctx));
  }
  assert.equal(plugin.id, 'universal-router');
  assert.equal(typeof plugin.setup, 'function');
  assert.doesNotThrow(() => { plugin.setup({ skill: { transform: (fn) => fn(null) } }); });
});
