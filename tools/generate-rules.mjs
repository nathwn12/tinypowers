// Generate checked-in routing artifacts from the Go binary (the canonical
// core in router.go/modes.go/main.go). Never hand-edit the outputs:
//   registry.json                            shared protocol v1 registry
//   muse-plugin/hooks/rules.json             Muse hook fallback table
//   muse-plugin/skills/tiny-powers/SKILL.md  copy of tiny-powers/SKILL.md
//
// Usage:
//   node tools/generate-rules.mjs           regenerate all three files
//   node tools/generate-rules.mjs --check   fail if any file has drifted
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { existsSync, mkdtempSync, readFileSync, writeFileSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const check = process.argv.includes('--check');
const norm = (s) => s.replace(/\r\n/g, '\n');
const sha256 = (s) => createHash('sha256').update(s).digest('hex');

function binaryPath() {
  const exe = process.platform === 'win32' ? 'tinypowers.exe' : 'tinypowers';
  const candidates = [process.env.TINYPOWERS_BIN, path.join(root, exe)].filter(Boolean);
  for (const c of candidates) if (existsSync(c)) return c;
  const tmp = mkdtempSync(path.join(os.tmpdir(), 'tinypowers-gen-'));
  const built = path.join(tmp, exe);
  execFileSync('go', ['build', '-o', built, '.'], { cwd: root, stdio: 'inherit' });
  return built;
}

const stdout = execFileSync(binaryPath(), ['--list', '--json'], { encoding: 'utf8' });
const exp = JSON.parse(stdout);
const generated = {
  source: 'tinypowers --list --json (router.go rules + embedded skills)',
  source_sha256: sha256(norm(stdout).trimEnd()),
  generator: 'tools/generate-rules.mjs',
};

const intentsByKey = new Map();
for (const it of exp.intents) {
  if (!intentsByKey.has(it.key)) intentsByKey.set(it.key, []);
  intentsByKey.get(it.key).push({ id: it.key, pattern: it.pattern });
}
const registry = {
  _generated: generated,
  schema_version: exp.schema_version,
  entries: exp.rules.map((r) => ({
    id: r.mode,
    kind: 'skill',
    intents: intentsByKey.get(r.mode) ?? [],
    skill: r.skill,
    procedure_tiers: ['short', 'checklist', 'full'],
  })),
};

const rules = {
  _generated: generated,
  baseDirective: exp.baseDirective,
  directives: { human: exp.directives.human, agent: exp.directives.agent, ultra: exp.directives.ultra },
  defaultAutonomy: exp.defaultAutonomy,
  offPattern: exp.offPattern,
  negatedPattern: exp.negatedPattern,
  actionPattern: exp.actionPattern,
  rules: exp.rules,
  intents: exp.intents.map((i) => ({ key: i.key, pattern: i.pattern })),
  procedures: exp.procedures,
};

const skillSource = norm(readFileSync(path.join(root, 'tiny-powers', 'SKILL.md'), 'utf8'));

const outputs = new Map([
  ['registry.json', JSON.stringify(registry, null, 2) + '\n'],
  [path.join('muse-plugin', 'hooks', 'rules.json'), JSON.stringify(rules, null, 2) + '\n'],
  [path.join('muse-plugin', 'skills', 'tiny-powers', 'SKILL.md'), skillSource],
]);

let drift = 0;
for (const [rel, text] of outputs) {
  const target = path.join(root, rel);
  let current = '';
  try { current = norm(readFileSync(target, 'utf8')); } catch {}
  if (current === text) continue;
  if (check) {
    console.error('DRIFT ' + rel + ' differs from generated output');
    drift++;
  } else {
    writeFileSync(target, text);
    console.log('generated ' + rel);
  }
}
if (drift) process.exit(1);
console.log(check ? 'PASS generated artifacts fresh' : 'done');
