import test from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, writeFileSync, rmSync, readFileSync, chmodSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import plugin, { hintForTask, resolveBinary } from './index.js';

const here = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(here, '..', '..');
const skillPath = path.join(repoRoot, 'tiny-powers', 'SKILL.md');

// Fake binary: routes "flaky" to a debug hint, exits 3 otherwise.
function makeFakeBin() {
  const dir = mkdtempSync(path.join(os.tmpdir(), 'tp-shim-'));
  const js = path.join(dir, 'fake.js');
  writeFileSync(
    js,
    "let s='';process.stdin.on('data',d=>s+=d);process.stdin.on('end',()=>{if(/flaky/i.test(s)){process.stdout.write('[tiny-powers/debug] systematic-debugging | fake procedure step\\nAutonomy: agent mode. fake\\n');process.exit(0);}process.exit(3);});\n"
  );
  if (process.platform === 'win32') {
    writeFileSync(path.join(dir, 'tinypowers.cmd'), '@echo off\r\n"' + process.execPath + '" "' + js + '" %*\r\n');
  } else {
    const sh = path.join(dir, 'tinypowers');
    writeFileSync(sh, '#!/bin/sh\nexec "' + process.execPath + '" "' + js + '" "$@"\n');
    chmodSync(sh, 0o755);
  }
  return dir;
}

// Real PluginContext shape: transform(cb) -> Promise<Registration> with a
// mutable editor, hook(name, cb) -> Promise<Registration> with a mutable request.
function makeCtx(env, opts = {}) {
  const isolated = { ...env, UNIVERSAL_ROUTER_STATE: path.join(os.tmpdir(), 'tp-test-state-' + process.pid + '.json') };
  env = isolated;
  const state = { transforms: [], hooks: {}, added: [], registrations: 0 };
  const skills = opts.skills ? opts.skills.slice() : [];
  const editor = {
    list: () => skills.map((s) => ({ ...s })),
    get: (id) => skills.find((s) => s.id === id),
    add: (s) => state.added.push(s),
    update: () => {},
    remove: () => {},
  };
  const reg = () => Promise.resolve({ dispose() {} });
  const ctx = {
    env,
    skill: {
      transform: (cb) => {
        state.transforms.push(cb);
        state.registrations++;
        return reg();
      },
    },
    session: {
      hook: (name, cb) => {
        state.hooks[name] = cb;
        state.registrations++;
        return reg();
      },
    },
  };
  return { ctx, state, editor };
}

test('registers tiny-powers skill through an editor that it mutates', async () => {
  const { ctx, state, editor } = makeCtx({ PATH: '' });
  const returned = plugin.setup(ctx);
  assert.equal(typeof returned.then, 'function');
  await returned;
  assert.equal(state.transforms.length, 1);
  state.transforms[0](editor);
  assert.equal(state.added.length, 1);
  const added = state.added[0];
  assert.equal(added.id, 'tiny-powers');
  assert.equal(added.name, 'tiny-powers');
  assert.equal(added.path, skillPath);
  assert.equal(added.content, readFileSync(skillPath, 'utf8'));
  assert.equal(plugin.id, 'tiny-powers');
  assert.equal(typeof plugin.setup, 'function');
});

test('skips add when the editor already has the skill', async () => {
  const existing = { id: 'tiny-powers', name: 'tiny-powers', path: '/host/ur/SKILL.md', content: 'host copy' };
  const { ctx, state, editor } = makeCtx({ PATH: '' }, { skills: [existing] });
  await plugin.setup(ctx);
  state.transforms[0](editor);
  assert.equal(state.added.length, 0);
  assert.equal(existing.content, 'host copy');
});

test('pushes a hint text part onto request system and stays silent otherwise', async () => {
  const fakeDir = makeFakeBin();
  try {
    const fakeBin = path.join(fakeDir, process.platform === 'win32' ? 'tinypowers.cmd' : 'tinypowers');
    const env = { ...process.env, PATH: fakeDir + path.delimiter + (process.env.PATH || ''), TINYPOWERS_BIN: fakeBin };
    const { ctx, state } = makeCtx(env);
    await plugin.setup(ctx);
    const hook = state.hooks.context;
    assert.equal(typeof hook, 'function');

    const request = { system: [{ type: 'text', text: 'base' }], messages: [{ role: 'user', content: 'fix a flaky test' }] };
    assert.equal(await hook(request), undefined);
    assert.equal(request.system.length, 2);
    assert.equal(request.system[1].type, 'text');
    assert.match(request.system[1].text, /^\[tiny-powers\/debug\] systematic-debugging \| fake procedure step/);
    assert.equal(request.system[0].text, 'base');
    assert.equal(request.messages[0].content, 'fix a flaky test');

    const noRoute = { system: [], messages: [{ role: 'user', content: 'tell me a story about clouds' }] };
    await hook(noRoute);
    assert.equal(noRoute.system.length, 0);

    const noSystem = { messages: [{ role: 'user', content: 'fix a flaky test' }] };
    assert.equal(await hook(noSystem), undefined);
    assert.equal(await hook(undefined), undefined);
  } finally {
    rmSync(fakeDir, { recursive: true, force: true });
  }
});

test('silent no-op with off env or a missing binary', async () => {
  const fakeDir = makeFakeBin();
  try {
    const env = { ...process.env, PATH: fakeDir + path.delimiter + (process.env.PATH || '') };
    const off = makeCtx({ ...env, UNIVERSAL_ROUTER_OFF: 'true' });
    await plugin.setup(off.ctx);
    assert.deepEqual(Object.keys(off.state.hooks), []);
    assert.equal(await hintForTask('fix a flaky test', { env: { ...env, TINYPOWERS_OFF: '1' } }), '');

    const noBin = { PATH: '', PATHEXT: '' };
    const real = resolveBinary({ PATH: '' }, [path.join(repoRoot, 'nope')]);
    assert.equal(real, null);
    const missing = makeCtx(noBin);
    // Setup resolves the real binary beside the repo root when present; the
    // explicit null override is what exercises the missing-binary no-op here.
    await plugin.setup(missing.ctx);
    assert.deepEqual(Object.keys(missing.state.hooks), ['context']);
    const { registerHook } = await import('./index.js');
    assert.equal(registerHook(missing.ctx, noBin, { binary: null }), false);
    assert.equal(await hintForTask('fix a flaky test', { env: noBin, binary: null }), '');
  } finally {
    rmSync(fakeDir, { recursive: true, force: true });
  }
});

test('never throws on partial ctx or throwing editor and hook', async () => {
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
    await assert.doesNotReject(async () => { await plugin.setup(ctx); });
  }
  // A host that resolves the registration but a callback that explodes.
  const boom = makeCtx({ PATH: '' });
  await plugin.setup(boom.ctx);
  assert.doesNotThrow(() => boom.state.transforms[0]({ get() { throw new Error('editor boom'); } }));
  assert.doesNotThrow(() => boom.state.transforms[0](undefined));
});
