import test from 'node:test';
import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import pluginDefault, { SuperpowersPlugin } from './index.js';

function captureErrors() {
  const errors = [];
  const orig = console.error;
  console.error = function () { errors.push(Array.from(arguments).map(String).join(' ')); };
  return { errors: errors, restore: function () { console.error = orig; } };
}

function skillsInto(captured) {
  return {
    skill: {
      transform: async function (fn) {
        await fn({ add: function (skill) { captured.push(skill); } });
      }
    }
  };
}

function hooksInto(hooks) {
  return {
    session: {
      hook: async function (name, fn) { hooks.set(name, fn); },
      get: async function (input) { return { id: input.sessionID }; }
    }
  };
}

test('default export keeps V1 server factory and V2 setup entrypoints', function () {
  assert.equal(pluginDefault.id, 'tinypowers');
  assert.equal(typeof pluginDefault.setup, 'function');
  assert.equal(typeof pluginDefault.server, 'function');
  assert.equal(pluginDefault.server, SuperpowersPlugin);
});

test('root and adapter share both Tinypowers entrypoints', async () => {
  if (!existsSync(new URL('../../adapters/opencode/index.js', import.meta.url))) return;
  const root = await import('../../index.js');
  assert.equal(root.SuperpowersPlugin, SuperpowersPlugin);
  assert.equal(root.default, pluginDefault);
});

test('all V2 request shapes skip user lookups for unrouted prompts', async () => {
  const hooks = new Map();
  const ctx = { ...skillsInto([]), ...hooksInto(hooks) };
  let calls = 0;
  ctx.session.get = async () => { calls++; return { id: 'smalltalk' }; };
  await pluginDefault.setup(ctx);
  assert.equal(hooks.get('context'), hooks.get('generate'));
  assert.equal(hooks.get('context'), hooks.get('compaction'));
  for (const callback of hooks.values()) {
    const content = [{ type: 'text', text: 'hello' }];
    await callback({sessionID: 'smalltalk', messages: [{role: 'user', content}]});
    assert.equal(content.length, 1);
  }
  assert.equal(calls, 0);
});

test('setup with full V2 ctx registers skills and session hooks', async function () {
  const captured = [];
  const hooks = new Map();
  const ctx = Object.assign({}, skillsInto(captured), hooksInto(hooks));
  await pluginDefault.setup(ctx);
  assert.equal(captured.length >= 10, true);
  const ids = captured.map(function (s) { return s.id; });
  assert.equal(ids.includes('using-superpowers'), true);
  assert.equal(ids.includes('systematic-debugging'), true);
  assert.deepEqual(Array.from(hooks.keys()).sort(), ['compaction', 'context', 'generate']);
});

test('setup with session-only ctx still registers hooks, injects hint, and warns about skill domain', async function () {
  const hooks = new Map();
  const cap = captureErrors();
  try {
    await pluginDefault.setup(hooksInto(hooks));
    assert.deepEqual(Array.from(hooks.keys()).sort(), ['compaction', 'context', 'generate']);
    const event = {
      sessionID: 'ses_test1',
      messages: [{ role: 'user', content: [{ type: 'text', text: 'fix the flaky login test.\n' }] }]
    };
    await hooks.get('context')(event);
    assert.equal(event.messages[0].content[0].text.startsWith('[tinypowers/debug]'), true);
    assert.equal(cap.errors.join('\n').includes('skill domain'), true);
  } finally {
    cap.restore();
  }
});

test('setup with skill-only ctx still registers skills and warns about session domain', async function () {
  const captured = [];
  const cap = captureErrors();
  try {
    await pluginDefault.setup(skillsInto(captured));
    assert.equal(captured.length >= 10, true);
    assert.equal(cap.errors.join('\n').includes('session hook domain'), true);
  } finally {
    cap.restore();
  }
});

test('setup with empty ctx is a silent no-op for the V1 invocation path', async function () {
  const cap = captureErrors();
  try {
    await pluginDefault.setup({});
    await pluginDefault.setup(null);
    assert.deepEqual(cap.errors, []);
  } finally {
    cap.restore();
  }
});

test('V1 factory registers skills path and injects routed hint into parts', async function () {
  const hooks = await SuperpowersPlugin({
    client: { session: { get: async function () { return { id: 'ses_x' }; } } }
  });
  const config = {};
  await hooks.config(config);
  assert.equal(Array.isArray(config.skills.paths), true);
  assert.equal(config.skills.paths.some(function (p) { return String(p).includes('tinypowers'); }), true);
  const output = {
    messages: [{
      info: { role: 'user', sessionID: 'ses_x' },
      parts: [{ type: 'text', text: 'fix the flaky login test.\n' }]
    }]
  };
  await hooks['experimental.chat.messages.transform']({}, output);
  assert.equal(output.messages[0].parts[0].text.startsWith('[tinypowers/debug]'), true);
});

test('tui module exists with id and setup for V2-family TUI loaders', async function () {
  const tuiPath = new URL('./tui.js', import.meta.url);
  assert.equal(existsSync(tuiPath), true);
  const mod = await import('./tui.js');
  assert.equal(mod.default.id, 'tinypowers');
  assert.equal(typeof mod.default.setup, 'function');
  await mod.default.setup({});
});

test('setup contains skill transform failure and still registers hooks', async function () {
  const hooks = new Map();
  const cap = captureErrors();
  try {
    const ctx = hooksInto(hooks);
    ctx.skill = { transform: async function () { throw new Error('skill boom'); } };
    await pluginDefault.setup(ctx);
    assert.deepEqual(Array.from(hooks.keys()).sort(), ['compaction', 'context', 'generate']);
    assert.equal(cap.errors.join('\n').includes('skill registration failed'), true);
  } finally { cap.restore(); }
});

test('setup contains session hook rejection and still registers skills', async function () {
  const captured = [];
  const cap = captureErrors();
  try {
    const ctx = skillsInto(captured);
    ctx.session = {
      hook: async function () { throw new Error('hook boom'); },
      get: async function (input) { return { id: input.sessionID }; }
    };
    await pluginDefault.setup(ctx);
    assert.equal(captured.length >= 10, true);
    assert.equal(cap.errors.join('\n').includes('session hook registration failed'), true);
  } finally { cap.restore(); }
});

test('V2 routing ignores super-agency hint parts on the same message', async function () {
  const hooks = new Map();
  const ctx = Object.assign({}, skillsInto([]), hooksInto(hooks));
  await pluginDefault.setup(ctx);
  const content = [
    { type: 'text', text: '[Super Agency / auto] specialist verify the output and confirm the checks' },
    { type: 'text', text: 'implement the requested feature for pagination' }
  ];
  await hooks.get('context')({ sessionID: 'ses_sa', messages: [{ role: 'user', content }] });
  assert.equal(content[0].text.startsWith('[tinypowers/build]'), true);
});

test('V2 worker header strips orchestrate but keeps workflow routing', async function () {
  const hooks = new Map();
  const ctx = Object.assign({}, skillsInto([]), hooksInto(hooks));
  await pluginDefault.setup(ctx);
  const header = 'You are a single Muse worker managed by Tide. Report evidence and limitations.\n';
  const orch = [{ type: 'text', text: header + 'delegate this work to parallel agents' }];
  await hooks.get('context')({ sessionID: 'ses_w1', messages: [{ role: 'user', content: orch }] });
  assert.equal(orch.length, 1);
  const fix = [{ type: 'text', text: header + 'fix the flaky login test.' }];
  await hooks.get('context')({ sessionID: 'ses_w2', messages: [{ role: 'user', content: fix }] });
  assert.equal(fix[0].text.startsWith('[tinypowers/debug]'), true);
});

test('V1 routing ignores super-agency hint parts on the same message', async function () {
  const hooks = await SuperpowersPlugin({
    client: { session: { get: async function () { return { id: 'ses_x' }; } } }
  });
  const output = {
    messages: [{
      info: { role: 'user', sessionID: 'ses_x' },
      parts: [
        { type: 'text', text: '[Super Agency / auto] specialist verify the output and confirm the checks' },
        { type: 'text', text: 'implement the requested feature for pagination' }
      ]
    }]
  };
  await hooks['experimental.chat.messages.transform']({}, output);
  assert.equal(output.messages[0].parts[0].text.startsWith('[tinypowers/build]'), true);
});
