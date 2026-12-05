# Agent Operating Protocol (AOP) v0.1

A vendor-neutral operating standard for systems of LLM agents: how instructions, policy, delegated work and context are layered so that agents are correct by construction and spend the fewest tokens and round trips per accepted task.

**Why.** Measured on a real multi-agent deployment (7 days, 271,575 round trips): 67.8% of weighted cost was the always-loaded prefix replayed on every round trip, 18.6% output, 6.5% tool results carried in context, 3.3% rejected calls and retries. Rules written as prose and enforced after the call, whole records returned for one field, prose briefs and reports, and polling waits are the causes. AOP removes each by design.

**Layers.**

| | What | Rule of thumb |
|---|---|---|
| L0 | Constitution, <= 1024 bytes, always loaded | only what no guard can decide |
| L1 | Policy as code: guards before every tool call | a rule a guard can decide never appears in a prompt |
| L2 | TaskContract in, Report out (JSON Schema) | acceptance is runnable; budget and authority are data |
| L3 | Context on demand: `fields`, `since`, handles, lazy typed tool APIs | nothing enters context before it is referenced |

Plus: prefix and round-trip budgets, an admission-control scheduler (queue, never reject), single-source content-addressed facts with expiry, and four mandatory metrics with a ratchet.

**Compatible with** AGENTS.md (the constitution can be the first section of AGENTS.md; nearest-file precedence is kept), MCP (guards in client or gateway, denials as `isError` tool results, projection as tool inputs, handles as resource links) and code-execution tool use ("code mode": generated typed APIs, results kept in the sandbox).

**Files.** spec/spec-v0.md (normative, 51 numbered requirements, each with rationale and test) · spec/constitution.md (L0 text) · spec/tool-projection.md (L3 conventions) · conformance/ (levels, checklist, measurement, privacy scan, negative examples) · schemas/ (TaskContract, Report, Fact; JSON Schema 2020-12) · examples/ · validate.mjs.

**Check.** `npm install && npm test` (runs `node validate.mjs` with ajv; zod >= 4 also works).

**Adopt in four steps.** 1) Put spec/constitution.md at the top of your AGENTS.md (or system prompt) and delete every prompt rule a guard can decide. 2) Move those rules into pre-call guards with allow/deny fixtures. 3) Delegate with TaskContracts and accept only Reports. 4) Add `fields`/`since`/handles to your read tools and publish the four metrics with a ratchet.

License: MIT.
