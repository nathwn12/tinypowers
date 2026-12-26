import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { readdirSync, readFileSync, rmSync, mkdtempSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const pluginRoot = path.resolve(here, '..');
const repoRoot = path.resolve(pluginRoot, '..');
const hookPath = path.join(here, 'route.mjs');
const goBin = path.join(repoRoot, process.platform === 'win32' ? 'tinypowers.exe' : 'tinypowers');
const tmp = mkdtempSync(path.join(os.tmpdir(), 'tiny-powers-hook-'));

function baseEnv(stateFile) {
  const env = { ...process.env, UNIVERSAL_ROUTER_STATE: stateFile };
  delete env.TINYPOWERS_OFF;
  delete env.UNIVERSAL_ROUTER_OFF;
  delete env.XDG_CONFIG_HOME;
  return env;
}

function runHook(payload, env = baseEnv(path.join(tmp, 'state.json'))) {
  const input = typeof payload === 'string' ? payload : JSON.stringify(payload);
  return spawnSync(process.execPath, [hookPath], {
    input, encoding: 'utf8', env, timeout: 5000, windowsHide: true,
  });
}

function parseHook(r) {
  assert.equal(r.status, 0, `hook exit=${r.status} stderr=${r.stderr}`);
  assert.equal(r.stderr, '', 'hook must not write to stderr');
  const lines = r.stdout.trim().split('\n');
  assert.equal(lines.length, 1, `expected exactly one JSON object, got ${r.stdout}`);
  const out = JSON.parse(lines[0]);
  assert.deepEqual(Object.keys(out), ['hookSpecificOutput']);
  assert.equal(out.hookSpecificOutput.hookEventName, 'UserPromptSubmit');
  assert.equal(typeof out.hookSpecificOutput.additionalContext, 'string');
  assert.equal('additional_context' in out.hookSpecificOutput, false, 'snake_case is rejected by Muse');
  return out.hookSpecificOutput.additionalContext;
}

const payload = prompt => ({
  hook_event_name: 'UserPromptSubmit',
  prompt,
  session_id: 'test-session',
  cwd: repoRoot,
  transcript_path: 'transcript.jsonl',
  model: 'test',
  permission_mode: 'default',
  turn_id: 'turn-1',
});

test('official UserPromptSubmit payload produces camelCase output', () => {
  const ctx = parseHook(runHook(payload('fix a flaky test')));
  assert.match(ctx, /^\[tiny-powers\/debug\] systematic-debugging \| /);
  assert.match(ctx, /Honor scope, permissions, tools and format\. Verify\./);
  assert.match(ctx, /\nAutonomy: agent mode\. /);
});

test('no-match and ordinary questions return empty additionalContext', () => {
  for (const prompt of ['hello', 'What is systematic-debugging?', 'Write a birthday greeting.', 'Add 7 and 9.', '']) {
    assert.equal(parseHook(runHook(payload(prompt))), '', `expected empty context for ${JSON.stringify(prompt)}`);
  }
});

test('opt-out phrases and env vars return empty additionalContext', () => {
  assert.equal(parseHook(runHook(payload('skip tinypowers fix this'))), '');
  assert.equal(parseHook(runHook(payload('no universal-router fix this'))), '');
  const env = baseEnv(path.join(tmp, 'state.json'));
  env.TINYPOWERS_OFF = '1';
  assert.equal(parseHook(runHook(payload('fix a flaky test'), env)), '');
  const env2 = baseEnv(path.join(tmp, 'state.json'));
  env2.UNIVERSAL_ROUTER_OFF = 'true';
  assert.equal(parseHook(runHook(payload('fix a flaky test'), env2)), '');
});

test('fail-open on malformed JSON, non-object JSON, and empty stdin', () => {
  for (const bad of ['{not json', '', 'null', '[]', '42', '{"prompt": 123}']) {
    assert.equal(parseHook(runHook(bad)), '', `expected empty context for ${JSON.stringify(bad)}`);
  }
});

test('mode switch persists in HOME-relative state', () => {
  const state = path.join(tmp, 'autonomy.json');
  rmSync(state, { force: true });
  const env = baseEnv(state);
  const switched = parseHook(runHook(payload('human mode: fix a flaky test'), env));
  assert.match(switched, /^\[tiny-powers\/debug\] systematic-debugging \| /);
  assert.match(switched, /Autonomy: human mode\. Gated: /);
  const later = parseHook(runHook(payload('fix a flaky test'), env));
  assert.match(later, /Autonomy: human mode\. Gated: /);
  const only = parseHook(runHook(payload('ultra mode'), env));
  assert.match(only, /^Autonomy: ultra mode\. Full autonomy/);
  assert.equal(JSON.parse(readFileSync(state, 'utf8')).autonomy, 'ultra');
});

test('no absolute paths in manifest or any file under muse-plugin/', () => {
  const manifest = JSON.parse(readFileSync(path.join(pluginRoot, '.muse-plugin', 'plugin.json'), 'utf8'));
  assert.equal(manifest.schemaVersion, 1);
  assert.equal(manifest.name, 'tiny-powers');
  assert.deepEqual(manifest.compat, { source: 'native', manifestDir: '.muse-plugin' });
  const caps = manifest.capabilities;
  assert.equal(caps.skills.length, 1);
  assert.equal(caps.commands.length, 1);
  assert.equal(caps.hooks.length, 1);
  assert.deepEqual(caps.mcpServers, []);
  assert.deepEqual(caps.reminders, []);
  const paths = [
    ...caps.skills.map(s => s.path),
    ...caps.commands.map(c => c.path),
    ...caps.hooks.flatMap(h => h.command.filter(part => !/^[A-Za-z0-9_.-]+$/.test(part))),
  ];
  for (const p of paths) {
    assert.equal(path.isAbsolute(p), false, `absolute path in manifest: ${p}`);
    assert.equal(p.includes('..'), false, `path traversal in manifest: ${p}`);
    assert.equal(p.includes('\\'), false, `backslash in manifest path: ${p}`);
    assert.ok(readFileSync(path.join(pluginRoot, p)), `missing manifest path: ${p}`);
  }
  const walk = dir => readdirSync(dir, { withFileTypes: true }).flatMap(e => {
    const full = path.join(dir, e.name);
    return e.isDirectory() ? walk(full) : [full];
  });
  const files = walk(pluginRoot);
  assert.ok(files.length >= 5, 'expected manifest, skill, command, hook and rules');
  // Build detectors from parts so the test does not contain the forbidden literals.
  const forbidden = [
    new RegExp('\\b[A-Za-z]:[\\\\/]'),
    new RegExp(['/', 'Users', '/'].join('')),
    new RegExp(['/', 'home', '/'].join('') + '[^/\\s]+'),
  ];
  const winExt = ['\\\\', '?', '\\\\'].join('');
  for (const file of files) {
    const text = readFileSync(file, 'utf8');
    for (const re of forbidden) {
      assert.doesNotMatch(text, re, `absolute path in ${path.relative(pluginRoot, file)}`);
    }
    assert.equal(text.includes(winExt), false, `absolute path in ${path.relative(pluginRoot, file)}`);
  }
});

// Representative tasks from router_test.go (intentCases, TestModes, TestScope,
// TestSpecialization, TestActionAndBackground, TestImplicitIntent, negative
// lists, coordination, and low-risk bundle).
const parityCases = [
  'speed up startup', 'reduce token cost', 'reduce CPU usage', 'reduce shipping costs',
  'no subagents. solve independent issues', 'No subagents. Fix independent bugs',
  'Fix independent bugs without delegation', 'Implement with agents. Do not delegate.',
  'fix failing tests ' + 'x'.repeat(8200) + ' skip tinypowers',
  'you aware you have tinypowers?', 'Do you have tinypowers?', 'What is systematic-debugging?',
  'What does tinypowers do?', 'How can we make testing faster?',
  'add', 'check', 'make', 'the tinypowers library',
  'please use tinypowers debug', 'Please invoke tinypowers build',
  'Explain the bug then fix it', 'Can you add pagination?', 'Check the source code',
  'check output', 'tinypowers checklist brainstorming', 'Hey, what is TDD?',
  'quick q: what is a worktree?', 'tell me what systematic-debugging does',
  'Hey, explain bounded-repair', 'quick question about verification-before-completion: what does it check?',
  'universal-router', 'run tinypowers', 'tinypowers, go', 'tinypowers checklist act',
  'please tinypowers checklist review the diff', 'Hey, fix the bug',
  'audit broken code', 'fix failing tests', 'make it faster', 'design a feature',
  'add pagination', 'verify output', 'tinypowers debug review', 'tinypowers',
  'hello', 'what is a bug?', 'skip tinypowers fix this',
  'address review comments', 'execute the plan', 'finish the branch',
  'use worktrees', 'write a skill', 'perfect weather', 'testament', 'hello there',
  'retry loop', 'same failure', 'failed twice', 'repeat until tests pass',
  'orchestrate this', 'delegate tests', 'coordinate workers', 'what is delegation?',
  'Fix a failing test. No other tools, files or delegation.',
  'Fix a failing test. No edits, shell, or subagents.',
  'Fix a failing test. Without file changes or delegation',
  'Fix a failing test. No tools and no delegation',
  'No edits. Delegate tests.',
  'Fix the failing test. Read only the systematic debugging skill. No file changes or delegation.',
  'Fix the failing test. no delegation', 'Fix the failing test. do not delegate',
  'Fix the failing test. without delegating',
  'Implement the following feature.\nA test failed after the design review.',
  'Write a plan for this issue.\nA test failed after the design review.',
  'Fix this issue.\nA test failed after the design review.',
  'Verify the reported resolution.\nA test failed after the design review.',
  'Review this diff.\nA test failed after the design review.',
  'Write a birthday greeting.', 'Add 7 and 9.', 'Translate the word review into Chinese.',
  'Add 2 tests for the birthday field', 'Fix a broken recipe parser',
  'There are several unrelated failures. Can you investigate?',
  'There is a plan document that needs to be executed.',
  'This change involves multiple steps across the database and web app.',
  'I have a plan document which needs to be executed. Use read_skill on the selected Tinypowers skill.',
  'Please use tinypowers skill', 'universal-router debug',
  'universal-router checklist brainstorming', 'what is tinypowers?',
  'universal-router checklist', 'fix the agent mode bug',
  'human mode: fix a flaky test', 'agent mode - write a plan',
  'ultra mode fix the bug', 'yolo mode fix the crash', 'use human mode fix the bug',
  'enable yolo. fix the bug', 'switch to ultra: fix the bug', 'mode ultra: fix the bug',
];

test('exact parity with the Go binary on representative router_test.go tasks', { skip: !readdirSync(repoRoot).includes(process.platform === 'win32' ? 'tinypowers.exe' : 'tinypowers') }, () => {
  const results = [];
  for (const task of parityCases) {
    const state = path.join(tmp, 'parity-state.json');
    rmSync(state, { force: true });
    const env = baseEnv(state);
    const go = spawnSync(goBin, [task], { input: '', encoding: 'utf8', env, timeout: 5000, windowsHide: true });
    assert.ok(go.status === 0 || go.status === 3, `go exit=${go.status} for ${JSON.stringify(task)} stderr=${go.stderr}`);
    const hook = parseHook(runHook(payload(task), env));
    const want = go.stdout.trim();
    if (hook !== want) results.push({ task, want: want.slice(0, 160), got: hook.slice(0, 160) });
  }
  assert.deepEqual(results, [], `${results.length}/${parityCases.length} parity mismatches`);
});