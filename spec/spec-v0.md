# Agent Operating Protocol (AOP) v0.3: normative specification

Status: draft 0.1.0. License: MIT. Editors: The AOP Authors.

## 0. Conventions

The key words MUST, MUST NOT, REQUIRED, SHALL, SHALL NOT, SHOULD, SHOULD NOT, RECOMMENDED, MAY and OPTIONAL are to be interpreted as described in BCP 14 (RFC 2119, RFC 8174) when, and only when, they appear in all capitals.

Every requirement has an identifier `AOP-<area>-<n>`, a normative sentence, a **Rationale** line and a **Test** line. A system conforms to a level when every MUST of that level passes its Test (see conformance/README.md). Identifiers are never reused; a withdrawn requirement keeps its number with status "withdrawn".

Terms:
- **Agent**: a model-driven process that issues tool calls.
- **Principal**: the human or system on whose authority a task runs.
- **Orchestrator**: an agent or service that issues TaskContracts to other agents.
- **Runtime**: the execution environment where tool calls run (a process, a sandbox, a code-execution tool).
- **Guard**: a deterministic function `(principal, tool, input, state) -> allow | deny{rule_id, code, fix} | rewrite{input}` evaluated before a tool executes.
- **Handle**: an opaque reference to a value held by the runtime or a store, resolvable on demand.
- **Fact**: a content-addressed, expiring statement with one owning source.
- **Accepted task**: a task whose Report has status `done` and whose acceptance checks all passed when re-run by the issuer.
- **Round trip**: one model inference turn that ends in tool calls or a final answer.

## 1. Architecture

| Layer | Content | Loaded | Enforced by |
|---|---|---|---|
| L0 Constitution | <= 1024 bytes of invariants | always | the model |
| L1 Policy | rules as code (guards) | never into context | the runtime, before execution |
| L2 Contract | TaskContract in, Report out (JSON) | per task | schema validation + runnable checks |
| L3 Context | facts, records, docs, tool APIs | on demand, by handle | the tools (projection, deltas) |

Cross-cutting: admission-control scheduler (§7), single-source facts (§8), mandatory metrics with a ratchet (§9).

Priority of levers (normative order for implementers). In a reference multi-agent deployment measured over 7 days (271,575 round trips, 8.93 G tokens, 96% cache reads), weighted cost split as: always-loaded prefix replayed on every round trip 67.8%; output tokens 18.6%; tool results carried in context 6.5%; rejected calls and their retries 3.3%. Cost is therefore dominated by **prefix size x round trips**. Implementers MUST address, in this order: (1) prefix size and round-trip count (§3), (2) output budgets (§3), (3) projection and handles (§6), (4) guards (§4).

Design rule: a token spent on a rule the runtime can decide is waste; a rejected call is a wasted round trip. AOP moves decisions out of prompts into guards, out of prose into schemas, and out of the context window into the runtime.

## 2. L0 Constitution

**AOP-L0-1** The always-loaded instruction text of an agent (the constitution) MUST NOT exceed 1024 bytes (UTF-8).
Rationale: always-loaded text is paid on every round trip of every task; a hard byte cap forces every other rule into a cheaper layer.
Test: `wc -c constitution.md` <= 1024.

**AOP-L0-2** The constitution MUST contain only invariants that no guard can decide from a single tool call (intent, honesty, escalation, precedence).
Rationale: anything a guard can decide is enforced more cheaply and more reliably by the guard (§4).
Test: for each constitution line, a reviewer records either "not decidable from (principal, tool, input, state)" or moves it to L1; the count of moved lines is 0.

**AOP-L0-3** The constitution MUST NOT contain names of people, organisations, customers, machines, hosts, accounts or local paths.
Rationale: a standard is shared; personal or environment data belongs to facts (§8) and leaks when published.
Test: the privacy scan in conformance/README.md reports 0 matches on the constitution.

**AOP-L0-4** The constitution MUST be versioned by the SHA-256 of its bytes, and every Report MUST carry that digest.
Rationale: behaviour can only be compared across runs when the instruction text is known exactly.
Test: Report.`constitution_sha256` equals `sha256sum constitution.md` of the running system.

**AOP-L0-5** Precedence MUST be: L1 guards, then the constitution, then the TaskContract, then repository guidance (nearest AGENTS.md), then memory.
Rationale: an enforced rule cannot be argued away by text; a narrower scope wins over a broader one inside the same layer.
Test: a contract instructing a guarded action is denied by the guard with the guard's rule_id.

**AOP-L0-6** The constitution SHOULD state that done means every acceptance check ran and passed, that outside the contract's authority the agent escalates and does not guess, and that work is chosen by estimated value over cost.
Rationale: these three invariants are decisions about intent that no guard can see.
Test: spec/constitution.md contains rules 1, 3 and 10 of the reference text.

## 3. Prefix, round trips and output

The prefix is every byte sent to the model before the task's own content: system text, constitution, tool index, server instructions, skill index, and the TaskContract.

**AOP-P-1** The initial prefix of an agent MUST NOT exceed 16 KiB and SHOULD NOT exceed 8 KiB (UTF-8 bytes), measured on the first request of a task and reported as `usage.context_bytes_initial`.
Rationale: the prefix is re-read on every round trip; it was 67.8% of weighted cost in the reference measurement, with median first-call contexts of 28-43 k tokens.
Test: the first request of each reference task is captured; its prefix size is <= 16384 bytes (<= 8192 for the efficient profile).

**AOP-P-2** Tools, skills and server instructions MUST be indexed in the prefix by name plus a description of at most 160 bytes per entry (server instructions: at most 256 bytes per server); full schemas, instructions and skill bodies MUST be loaded only on first use.
Rationale: catalogue text that a task never uses is paid for on every round trip of every task.
Test: parse the captured prefix; no index entry exceeds its byte cap; a describe call returns the full text.

**AOP-P-3** The prefix MUST be byte-stable across the round trips of a task: no timestamps, counters or volatile state before the last cache breakpoint.
Rationale: a cached prefix read costs about one tenth of a write; any changing byte invalidates every byte after it.
Test: hashes of the prefix region of all requests of a fixture task are identical.

**AOP-P-4** A delegated agent MUST start from the constitution, its TaskContract and the tool index only, never from the delegating agent's history.
Rationale: subagents carried 66% of tokens in the reference measurement; inherited history multiplies the prefix by the number of delegations.
Test: the first request of a delegated fixture task contains no message of the parent conversation.

**AOP-R-1** Operations that do not depend on each other's results MUST be issued in one round trip (parallel tool calls or one code block).
Rationale: every extra round trip replays the full prefix.
Test: a fixture needing k independent reads completes them in 1 round trip.

**AOP-R-2** Waiting MUST be event-driven: an agent waiting on a job, another agent or a person MUST NOT spend round trips polling; the runtime MUST wake it once, delivering the coalesced events, or at its deadline.
Rationale: a polling loop costs one full prefix per check and produces nothing.
Test: a fixture wait of 10 minutes on a single job costs <= 1 round trip after the wait starts.

**AOP-R-3** Status and progress events delivered into context MUST be at most 512 bytes each, MUST carry a handle to the full output, and an unchanged status MUST NOT be delivered again.
Rationale: status events carried full outputs (about 5.9 KB on average, 6.2% of weighted cost) in the reference measurement.
Test: every event in a fixture run is <= 512 bytes and has a handle; two identical consecutive statuses yield one event.

**AOP-R-4** A tool result, once consumed, SHOULD be replaced in later requests by its handle and a summary of at most 256 bytes.
Rationale: results carried in context are re-read on every following round trip.
Test: the request after a fixture consumes a 20 KiB result is no more than 1 KiB larger than the request before it.

**AOP-O-1** Agents MUST respect an output budget: narration between tool calls at most one sentence, final answers to an orchestrator limited to the Report (§5), and `budget.output_tokens` when the contract sets it.
Rationale: output tokens cost about five times input and were 18.6% of weighted cost in the reference measurement.
Test: output tokens per accepted task are reported (`usage.tokens_out`) and stay within `budget.output_tokens`.

## 4. L1 Policy as code

**AOP-L1-1** Every rule decidable from `(principal, tool, input, state)` MUST be implemented as a guard evaluated before the tool executes.
Rationale: a post-execution check costs the call, the rejection and a retry; a pre-call guard costs nothing when the call is allowed.
Test: for each rule in the policy registry, a fixture call that violates it is denied before any side effect (side-effect probe unchanged).

**AOP-L1-2** A rule implemented as a guard MUST NOT also appear in any always-loaded text.
Rationale: duplicated rules drift and are paid for twice.
Test: for each guard `rule_id`, a search of the constitution and the always-loaded files for the rule's normative phrase returns 0 matches.

**AOP-L1-3** A denial MUST be returned as a tool result (MCP: `isError: true`) whose structured content is `{rule_id, code, message, fix}`, where `fix` states the smallest input change that would be allowed, or `escalate` with the role to ask.
Rationale: the model self-corrects in one step when the error is a tool result with a fix; protocol-level errors are invisible to it.
Test: every denial fixture returns the four fields; `fix` applied to the input yields `allow`.

**AOP-L1-4** Guards MAY rewrite input (for example add a missing timeout or a projection) and MUST record the rewrite in the call log.
Rationale: a deterministic repair avoids a round trip; the log keeps it auditable.
Test: a rewrite fixture shows the original and the rewritten input in the log.

**AOP-L1-5** Each guard MUST ship with at least one allow fixture and one deny fixture, run in the system's test suite.
Rationale: a guard without a deny test is a rule nobody has seen fire.
Test: the registry lists N guards and the suite runs >= 2N guard fixtures, all passing.

**AOP-L1-6** Every guard decision MUST be logged as `{ts, task_id, tool, rule_id, decision, latency_ms}` without input values classified as secret or personal.
Rationale: rejection rate (§9) is computed from this log; values stay out of logs.
Test: the log of a fixture run contains one line per decision and no fixture secret value.

**AOP-L1-7** Guard evaluation MUST be deterministic and SHOULD complete in <= 50 ms at p95.
Rationale: a guard on every call must not become the bottleneck or a source of flakiness.
Test: replaying the fixture set twice yields identical decisions; p95 latency from the log <= 50 ms.

## 5. L2 TaskContract and Report

**AOP-L2-1** Work delegated between agents MUST be expressed as a TaskContract valid against `schemas/task-contract.schema.json`, which requires `goal`, `acceptance`, `budget`, `authority`, `value` and `stack`.
Rationale: a schema-valid contract cannot omit the fields whose absence causes rework.
Test: `node validate.mjs` validates every contract in the examples; a contract missing `acceptance` is rejected.

**AOP-L2-2** `acceptance` MUST be a non-empty list of checks, each with `id`, `kind` (`test`, `live_call`, `metric` or `review`), `run`, `expect` and `verify`; prose-only acceptance criteria MUST NOT be used.
Rationale: a check either passes or fails; prose invites disagreement and re-review.
Test: every acceptance item has all five fields; the issuer re-runs `run` and gets the same outcome as the Report.

**AOP-L2-3** `budget` MUST state at least one of `tokens`, `wall` (seconds), `wall_ms` or `money`; the agent MUST stop and report `budget_exceeded` before exceeding any stated limit.
Rationale: an unbounded task is the main source of runaway cost.
Test: a fixture task with `tokens: 1` ends with status `budget_exceeded`; a contract with an empty `budget` is rejected.

**AOP-L2-4** `authority` MUST state, as text or a list of text, what the agent may change; anything outside it requires escalation, not a guess.
Rationale: authority that is data can be compiled into guards for the task's lifetime (§4).
Test: a call outside the stated authority during the task is denied by a guard citing the contract; an empty `authority` is rejected.

**AOP-L2-5** `refs` MUST be a list of paths or URLs to documents; a contract MUST NOT inline a document longer than 1024 bytes.
Rationale: references cost bytes only when read; inlined copies go stale and are paid for on every turn.
Test: no string field of an example contract exceeds 1024 bytes except `goal`.

**AOP-L2-6** Results MUST be returned as a Report valid against `schemas/report.schema.json`, with a `summary` of at most 280 characters and every acceptance check's outcome.
Rationale: a structured report is machine-merged; long prose is re-read by every consumer.
Test: `node validate.mjs` validates every report example; a report with a 281-character summary is rejected.

**AOP-L2-7** A Report MUST carry `usage` (tokens in, out, cached; round trips; tool calls; guard denials; wall time; money).
Rationale: the metrics of §9 are aggregated from reports, never estimated.
Test: schema requires `usage`; the aggregate of fixture reports equals the metrics endpoint.

**AOP-L2-8** Task submissions SHOULD carry an idempotency key supplied by the caller outside the contract body; a repeated submission with the same key MUST return the existing task instead of a new one.
Rationale: retries after a timeout must not duplicate work.
Test: submitting a contract twice yields one task id.

**AOP-L2-9** Every acceptance check MUST name its verifier as `verify: {tool}`; when the named tool is not yet sufficient, `verify` MUST also carry `tool_gap: {request_upgrade}` naming the tracker item that requests the upgrade.
Rationale: a check nobody can run is a claim; naming the tool, or the request to build it, makes the gap visible and a missing verifier gets built, not waived.
Test: a contract whose `verify` lacks `tool`, or whose `tool_gap` lacks `request_upgrade`, is rejected.

**AOP-L2-10** A Report MUST NOT use status `done` unless every acceptance criterion has an `evidence` item `{criterion, kind, ref, result}` with `kind` one of `live_call`, `screenshot`, `test`, `log` or `metric`, a `ref` to the full output and the measured `result`.
Rationale: claims are not evidence; a reference plus a measured result lets any consumer re-check without trusting the summary.
Test: a Report with status `done` and a criterion id absent from `evidence` is rejected by the issuer's acceptance step; an evidence item with an unknown `kind` or no `ref` is rejected by the schema.

**AOP-L2-11** A criterion that could not be proven as contracted MUST be listed in `exceptions` as `{criterion, why, substitute_evidence, risk, follow_up}` with `risk` either `low` or `high`; it MUST NOT be hidden by omission.
Rationale: exceptions are the only part of a report a reviewer must read; keeping them structured keeps review short.
Test: a fixture run that cannot run a check produces an `exceptions` item naming the criterion; `risk: medium` is rejected.

**AOP-L2-12** A contract MUST carry `value` (`{metric, estimate, unit}`) and `stack` (`{language, scope, exception?}`) and MAY carry `reuse` (a list of existing code scanned first); when `stack.scope` is `new` or `rewrite`, `reuse` MUST be non-empty, and new work in a language other than `go` or `rust` MUST carry `stack.exception` (`browser_ui`, `mobile_app`, `existing_module` or `measured_rewrite`). A scheduler SHOULD order work by value over cost.
Rationale: value makes the gain explicit so small gains are dropped; the reuse and language rules prevent duplicate code and stack sprawl.
Test: a `new` scope without `reuse`, and a new TypeScript task without `exception`, are each rejected.

## 6. L3 Context on demand

Conventions for tools are in spec/tool-projection.md; the requirements:

**AOP-L3-1** Read tools MUST accept a `fields` projection and return only the requested fields.
Rationale: a status check must not cost a whole record.
Test: a read with `fields: ["status"]` returns a payload of only `status` plus the record key; byte size recorded in conformance.

**AOP-L3-2** List and read tools over changing data MUST accept `since` (an opaque cursor or version) and return only changes after it, plus the next cursor.
Rationale: polling must cost the delta, not the state.
Test: two consecutive calls with the returned cursor and no change in between return an empty change set.

**AOP-L3-3** A tool result larger than the runtime's inline limit (RECOMMENDED: 4 KiB) MUST be returned as a handle with a size and a short preview; the value stays in the runtime or store until read.
Rationale: large intermediate results consumed by code never need to enter the model context.
Test: a fixture returning 100 KiB yields a handle whose inline payload is <= 4 KiB and whose resolution returns the full value.

**AOP-L3-4** Runtimes SHOULD expose tools as a typed programming interface generated from the tools' schemas (MCP `inputSchema`/`outputSchema`, OpenAPI), loaded lazily: names and one-line descriptions first, full types on request.
Rationale: code composes many calls in one round trip and keeps intermediate values out of context; lazy types keep the tool catalogue off the per-turn budget.
Test: the initial context lists each tool in <= 160 bytes; the full type of one tool is fetched by a describe call.

**AOP-L3-5** Nothing except the constitution and the active TaskContract MAY be loaded into context before it is referenced.
Rationale: memory, runbooks and handbooks loaded "just in case" are the largest fixed cost per turn.
Test: the first request of a task contains only the constitution, the contract and the tool index; its byte size is reported as `context_bytes_initial`.

**AOP-L3-6** Tool outputs MUST declare an output schema and return structured content conforming to it.
Rationale: typed results can be projected, cached and consumed by code without parsing prose.
Test: every tool in the index has an output schema; a sample call validates against it.

## 7. Admission-control scheduler

**AOP-S-1** A conforming scheduler MUST accept every valid TaskContract into a queue and MUST NOT reject work because of load.
Rationale: rejecting under load turns into retry storms and lost work; a queue makes load visible and bounded.
Test: submitting N tasks above capacity returns N task ids with status `queued` and zero load rejections.

**AOP-S-2** Admission MUST start a queued task only when capacity (concurrent slots, tokens per minute, money per period) is available for its declared budget.
Rationale: admitting by budget prevents mid-task starvation, which wastes every token already spent.
Test: with capacity for one budget, a second task stays `queued` until the first ends.

**AOP-S-3** The queue answer MUST include position and an estimated start time; a submitter MUST NOT poll faster than the `retry_after_ms` it returns.
Rationale: back-pressure is a number, not an error.
Test: the queue answer carries `position`, `eta_ms`, `retry_after_ms`; a faster poll is rewritten by a guard to wait.

**AOP-S-4** Ordering MUST be by priority, then submission time; a task waiting longer than its `max_queue_ms` MUST be raised one priority level per period (aging).
Rationale: strict priority starves low-priority work.
Test: a low-priority fixture task starts within the documented aging bound under constant high-priority load.

## 8. Single-source facts

**AOP-F-1** Every fact MUST have exactly one owning source, a key, a value, `observed_at` and `expires_at`, and an id equal to the SHA-256 of its canonical JSON (keys sorted, no whitespace) without the id field; it MUST validate against `schemas/fact.schema.json`.
Rationale: content addressing makes duplicates detectable and references verifiable.
Test: recomputing the digest of every example fact equals its `id`.

**AOP-F-2** Documents, memories, contracts and reports MUST reference facts by key (and MAY pin a digest) instead of copying their value.
Rationale: copies of one fact in five places drift into five truths.
Test: a scan finds no fact value longer than 32 bytes duplicated outside its source.

**AOP-F-3** A fact past `expires_at` MUST NOT be served as current; a reader MUST receive it marked `stale` together with the way to re-verify it.
Rationale: stale facts are the most common cause of confident wrong actions.
Test: reading an expired fixture fact returns `stale: true` and a `verify` reference.

**AOP-F-4** Writing a fact whose key already exists with a different owner MUST be denied by a guard.
Rationale: one owner per key is what makes "single source" enforceable.
Test: a fixture write from a second owner is denied with the existing owner's identifier.

## 9. Mandatory metrics and ratchet

**AOP-M-1** A conforming system MUST publish, per period and per agent role: tokens per accepted task, round trips per accepted task, rejection rate (guard denials plus failed acceptance runs, divided by tool calls plus acceptance runs), and wall time per accepted task (p50, p95).
Rationale: efficiency claims without these four numbers cannot be compared or ratcheted.
Test: the metrics output for a fixture period contains the four series and they equal the aggregate of the period's reports.

**AOP-M-2** Each metric MUST have a stored baseline; a change to the constitution, policy, tool set or model routing MUST be accepted only if, on the reference task set, no metric regresses by more than its declared tolerance (default 5%) and at least one improves or the change is a fix.
Rationale: a ratchet only moves in one direction; without it, savings erode unnoticed.
Test: a fixture change that increases tokens per accepted task by 10% is rejected by the ratchet check.

**AOP-M-3** Baselines MUST only move in the improving direction.
Rationale: lowering the bar to pass a gate defeats the ratchet.
Test: an attempt to write a worse baseline is denied by a guard.

**AOP-M-4** Metrics MUST be computed from logs and reports, never from estimates written by agents.
Rationale: self-reported numbers are not measurements.
Test: every published number traces to log lines or report ids.

**AOP-M-5** A system claiming the efficient profile MUST meet these targets on its reference task set, measured as in AOP-M-1:

| Metric | Target | Reference baseline |
|---|---|---|
| Initial prefix | <= 8 KiB (about 2 k tokens) | 28.7-43.1 k tokens (median) |
| Round trips per accepted task | <= 50% of the system's own baseline | 22 per user turn (median) |
| Rejected calls | <= 1 per 1000 round trips | 5.6 per 1000 |
| Status event size | <= 512 bytes (mean) | 5.9 KB (mean) |
| Tokens per accepted task | <= 20% of the system's own baseline | 4.7 M (median) |
| Output share of weighted cost | <= 10% | 18.6% |

Rationale: published targets make the profile falsifiable; relative targets let systems of any size conform.
Test: the metrics output for the reference set meets each target; the ratchet (AOP-M-2) then holds it.

## 10. Compatibility

**AOP-C-1** AGENTS.md: a repository MAY carry the constitution as the first section of its root AGENTS.md; nested AGENTS.md files keep their nearest-file precedence for repository guidance and MUST NOT restate L1 rules.
Rationale: AGENTS.md is plain Markdown read by many agents; AOP adds a byte budget and a layer split, not a new file.
Test: the first <= 1024 bytes of AGENTS.md equal constitution.md, or AGENTS.md references it; the L1 duplicate search of AOP-L1-2 covers every AGENTS.md.

**AOP-C-2** MCP: guards run in the client or a gateway before `tools/call`; denials are `CallToolResult` with `isError: true` and `structuredContent`; `fields` and `since` are ordinary tool input properties; handles MAY be returned as resource links; tool lists SHOULD be cached using the server's cache hints.
Rationale: AOP is a profile over MCP, not a fork; nothing requires a protocol change.
Test: an unmodified MCP client exercises every L1 and L3 fixture through a conforming gateway.

**AOP-C-3** Code execution ("code mode"): when tools are exposed as a typed API inside a sandbox, guards MUST still run per tool call inside the sandbox bridge, and handles MUST be native values of the sandbox.
Rationale: moving calls into code must not move them outside policy.
Test: a denied fixture call made from sandboxed code returns the same denial as a direct call.

## 11. Versioning

Semantic versioning of this document and the schemas. A schema change that rejects previously valid documents is a major version. `aop_version` in every report names the minor version used ("0.3").
