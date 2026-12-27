import test from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, rmSync, readFileSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import plugin, { hintForTask, resolveBinary } from './index.js';

const here = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(here, '..', '..');
const skillPath = path.join(repoRoot, 'tiny-powers', 'SKILL.md');

import { execFileSync } from 'node:child_process';
const temp = mkdtempSync(path.join(os.tmpdir(), 'tp-router-'));
test.after(() => rmSync(temp, { recursive: true, force: true }));
const binary = path.join(temp, process.platform === 'win32' ? 'router.exe' : 'router');
execFileSync('go', ['build', '-o', binary, '.'], { cwd: repoRoot });

// Real PluginContext shape: transform(cb) -> Promise<Registration> with a
// mutable editor, hook(name, cb) -> Promise<Registration> with a mutable request.
function makeCtx(env, opts = {}) {
  const isolated = { TINYPOWERS_BIN: binary, ...env, UNIVERSAL_ROUTER_STATE: path.join(os.tmpdir(), 'tp-test-state-' + process.pid + '.json') };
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

test('routes only the latest user text and coalesces concurrent calls', async () => {
  const { ctx, state } = makeCtx({ ...process.env, TINYPOWERS_BIN: binary });
  await plugin.setup(ctx);
  const hook = state.hooks.context;
  const request = { sessionID: 'one', system: [], messages: [
    { role: 'user', content: 'review a change' },
    { role: 'user', content: [{ type: 'text', text: 'fix flaky tests' }] },
    { role: 'assistant', content: 'plan the release' },
  ] };
  await Promise.all([hook(request), hook(request)]);
  assert.equal(request.system.length, 1);
  assert.match(request.system[0].text, /^\[tiny-powers\/debug\] systematic-debugging \| Reproduce/);
  assert.doesNotMatch(request.system[0].text, /Autonomy|YOLO/);
  request.system = [];
  request.messages.push({ role: 'user', content: [{ type: 'image', text: 'debug' }] });
  await hook(request);
  assert.deepEqual(request.system, []);
  for (const content of ['hello', 'skip tinypowers and fix flaky tests', 'x'.repeat(65537)]) {
    request.messages.push({ role: 'user', content });
    await hook(request);
    assert.deepEqual(request.system, []);
  }
  request.messages.push({ role: 'user', content: 'benchmark latency' });
  await hook(request);
  assert.match(request.system[0].text, /measuring-performance/);
  await hook(undefined);
});

test('off, absent executable and invalid output fail open', async () => {
  for (const env of [{ UNIVERSAL_ROUTER_OFF: 'true' }, { TINYPOWERS_BIN: path.join(temp, 'missing') }]) {
    const { ctx, state } = makeCtx(env);
    await plugin.setup(ctx);
    assert.deepEqual(Object.keys(state.hooks), []);
  }
  assert.equal(resolveBinary({ PATH: '' }, [temp + '-missing']), null);
  assert.equal(await hintForTask('fix failures', { binary: null }), '');
  assert.equal(await hintForTask('fix failures', { binary: process.execPath }), '');
  assert.equal(await hintForTask('fix failures', { binary, env: { TINYPOWERS_OFF: '1' } }), '');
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
