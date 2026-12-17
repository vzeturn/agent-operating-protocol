#!/usr/bin/env node
// AOP v0 conformance check for this document set (zero network, read-only).
//   node validate.mjs [base-dir]
// 1. every schemas/*.schema.json compiles; 2. examples/*.<kind>.json validate against schemas/<kind>.schema.json;
// 3. every negative example (conformance/invalid or examples/invalid) is rejected; 4. constitution.md <= 1024 bytes;
// 5. fact ids equal sha256 of the canonical JSON without id; 6. every spec requirement has Rationale and Test lines.
// Engine: ajv (draft 2020-12) when installed, else zod >= 4 (z.fromJSONSchema). Exit 0 = all pass.
import { readFileSync, readdirSync, existsSync } from 'node:fs';
import { createHash } from 'node:crypto';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const base = process.argv[2] ?? dirname(fileURLToPath(import.meta.url));
const KINDS = { contract: 'task-contract', report: 'report', fact: 'fact' };
const failures = [];
let passed = 0;
const ok = (cond, msg) => { if (cond) passed++; else failures.push(msg); };
const first = (...paths) => paths.map((p) => join(base, p)).find((p) => existsSync(p));
const readJson = (p) => JSON.parse(readFileSync(p, 'utf8'));
const jsonFiles = (dir) => (dir && existsSync(dir) ? readdirSync(dir).filter((f) => f.endsWith('.json')).sort() : []);

async function loadEngine() {
  try {
    const { default: Ajv2020 } = await import('ajv/dist/2020.js');
    const ajv = new Ajv2020({ allErrors: true, strict: true, strictTypes: false, strictRequired: false, keywords: ['x-fix'] });
    return { name: 'ajv', compile: (s) => { const v = ajv.compile(s); return (d) => (v(d) ? null : ajv.errorsText(v.errors)); } };
  } catch (e) {
    if (e.code !== 'ERR_MODULE_NOT_FOUND') throw e;
  }
  const { z } = await import('zod');
  if (typeof z.fromJSONSchema !== 'function') throw new Error('zod >= 4 with fromJSONSchema, or ajv, is required');
  return { name: 'zod', compile: (s) => { const t = z.fromJSONSchema(s); return (d) => { const r = t.safeParse(d); return r.success ? null : r.error.issues.map((i) => `${i.path.join('.')}: ${i.message}`).join('; '); }; } };
}

const canonical = (v) => Array.isArray(v) ? `[${v.map(canonical).join(',')}]`
  : v && typeof v === 'object' ? `{${Object.keys(v).sort().map((k) => `${JSON.stringify(k)}:${canonical(v[k])}`).join(',')}}`
  : JSON.stringify(v);
export const factId = (fact) => { const { id: _id, ...rest } = fact; return createHash('sha256').update(canonical(rest)).digest('hex'); };

const engine = await loadEngine();
const schemaDir = join(base, 'schemas');
const validators = {};
for (const [suffix, name] of Object.entries(KINDS)) {
  const p = join(schemaDir, `${name}.schema.json`);
  ok(existsSync(p), `missing schema ${p}`);
  if (existsSync(p)) validators[suffix] = engine.compile(readJson(p));
}
const kindOf = (f) => Object.keys(KINDS).find((k) => f.endsWith(`.${k}.json`));

const exDir = join(base, 'examples');
for (const f of jsonFiles(exDir)) {
  const k = kindOf(f);
  ok(k, `${f}: name must end in .contract.json, .report.json or .fact.json`);
  if (!k) continue;
  const doc = readJson(join(exDir, f));
  const err = validators[k](doc);
  ok(err === null, `examples/${f} should be valid: ${err}`);
  if (k === 'fact') ok(doc.id === factId(doc), `examples/${f}: id ${doc.id} != sha256 ${factId(doc)}`);
}
const negDir = first('conformance/invalid', 'examples/invalid');
const negatives = jsonFiles(negDir);
ok(negatives.length > 0, 'no negative examples found');
for (const f of negatives) {
  const k = kindOf(f);
  ok(k, `${f}: name must end in .contract.json, .report.json or .fact.json`);
  if (k) ok(validators[k](readJson(join(negDir, f))) !== null, `${f} should be rejected but validated`);
}

const constitution = first('constitution.md', 'spec/constitution.md');
ok(constitution, 'constitution.md not found');
if (constitution) {
  const size = readFileSync(constitution).length;
  ok(size <= 1024, `constitution.md is ${size} bytes (limit 1024)`);
}

const spec = first('spec-v0.md', 'spec/spec-v0.md');
ok(spec, 'spec-v0.md not found');
if (spec) {
  const lines = readFileSync(spec, 'utf8').split('\n');
  const ids = new Set();
  lines.forEach((l, i) => {
    const m = l.match(/^\*\*(AOP-[A-Z0-9]+-\d+)\*\*/);
    if (!m) return;
    ok(!ids.has(m[1]), `${m[1]} defined twice`);
    ids.add(m[1]);
    const end = lines.findIndex((x, j) => j > i && /^(\*\*AOP-|## )/.test(x));
    const body = lines.slice(i + 1, end === -1 ? undefined : end);
    ok(body.some((x) => /^Rationale: \S/.test(x)) && body.some((x) => /^Test: \S/.test(x)), `${m[1]} needs Rationale and Test lines`);
  });
  ok(ids.size >= 30, `only ${ids.size} requirements found`);
}

if (failures.length) {
  console.error(`AOP validate (${engine.name}): ${failures.length} failed, ${passed} passed`);
  for (const f of failures) console.error(`  FAIL ${f}`);
  process.exit(1);
}
console.log(`AOP validate (${engine.name}): ${passed} checks passed`);
