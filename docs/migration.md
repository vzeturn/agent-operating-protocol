# Moving from 0.1 or 0.3 to 0.2612.1

## What to do

1. Take the old constitution out of your prompt or AGENTS.md. Then install the new text as the [README](../README.md) describes. It stands between `<!-- aop:begin -->` and `<!-- aop:end -->`, so a later version replaces only that part.
2. Move your own names, commands, limits and language choices into one profile ([example](../examples/small-team.profile.json)).
3. If you validate TaskContracts: `brief.schema.json` replaces `task-contract.schema.json`. `value`, `stack`, `reuse` and `verify` are gone, `budget` is now `limit`, `run` and `expect` stay.
4. If you validate reports: `exceptions` is now `not_checked`; the hash of the constitution is now `aop`, the version.
5. The fact schema and the scheduler have no replacement. Keep yours if they serve you.

From 0.1 the steps are the same; everything 0.3 added to 0.1 is in the table below.

## What happened to each requirement

Each requirement of 0.3 was judged by one question: is there a published source or a measurement that supports it for any team? Result: 20 kept, 19 rewritten, 17 removed. "Judgement" means that we found no source. The new place is a rule number, for example plan-4 in `aop/plan.md`; runtime numbers are in [runtime.md](runtime.md).

| Requirement | Content | Verdict | Reason | Now |
|---|---|---|---|---|
| AOP-L0-1 | Constitution at most 1024 bytes | rewrite | The model pays for tokens, not bytes. The guide value is now 500 tokens with the index, counted with a tokenizer: a warning above it, a refusal above twice as much. The numbers are judgement. | validator |
| AOP-L0-2 | Only what no guard can decide | keep | A program is more reliable and costs no tokens ([Claude Code](https://code.claude.com/docs/en/best-practices.md)). | architecture, learn-2 |
| AOP-L0-3 | No names, hosts, paths | rewrite | A rule about our text, not for agents: a check does it. | validator |
| AOP-L0-4 | Hash of the constitution in each report | remove | Heavy for every report. The report names the version instead. | report schema |
| AOP-L0-5 | Precedence | rewrite | Put the principal above the text, and named the profile. | core-9 |
| AOP-L0-6 | Constitution mentions done, escalation, value | remove | A rule about rules; the sentences themselves are in the core. | core-2, core-4 |
| AOP-P-1 | Prefix at most 16 KiB | remove | No source for the number. Each layer has its own limit now. | architecture |
| AOP-P-2 | Index tools by name, load the rest on use | keep | Common practice of current tools ([Agent Skills](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices.md)); byte numbers removed. | runtime-6 |
| AOP-P-3 | Prefix byte-stable | keep | Needed for prompt caching ([source](https://platform.claude.com/docs/en/build-with-claude/prompt-caching.md)). | runtime-7, cost-6 |
| AOP-P-4 | Worker starts without the history | rewrite | Shorter; the brief replaces the contract. | runtime-8, plan-4 |
| AOP-R-1 | Independent calls in one round trip | remove | Current models and tools do it; no measured gain from the sentence. | none |
| AOP-R-2 | Wait by event | rewrite | Kept as a rule for agents and a duty of the runtime. Judgement. | plan-7, runtime-9 |
| AOP-R-3 | Status events at most 512 bytes | rewrite | Number removed; an unchanged status is not sent. | runtime-9 |
| AOP-R-4 | Replace consumed results by a handle | remove | Tools do this themselves now, and it can break the cached prefix. | runtime-10 |
| AOP-O-1 | At most one sentence between calls | remove | A matter of taste of one team; belongs in a profile. | profile |
| AOP-L1-1 | Decidable rules run as guards | keep | OWASP: enforce outside the model ([LLM06](https://genai.owasp.org/llmrisk/llm062025-excessive-agency/)). | runtime-1 |
| AOP-L1-2 | Guarded rule not repeated in text | keep | One rule, one place. | runtime-1 |
| AOP-L1-3 | Denial names rule and fix | keep | The agent needs the way out. Judgement. | runtime-2 |
| AOP-L1-4 | Guards may rewrite and record it | rewrite | Only the record is a duty. | runtime-4 |
| AOP-L1-5 | Allow and deny fixture per guard | keep | A guard is code and needs tests. | runtime-3 |
| AOP-L1-6 | Log decisions without secrets | keep | OWASP asks for logs of tool calls ([agentic](https://genai.owasp.org/download/52117/?tmstv=1765059207)). | runtime-4 |
| AOP-L1-7 | Deterministic, 50 ms at p95 | rewrite | Deterministic stays; no source for the 50 ms. | runtime-3 |
| AOP-L2-1 | Delegate by TaskContract | rewrite | The six parts of a brief are the rule; JSON is one form of it, not a duty ([source](https://www.anthropic.com/engineering/multi-agent-research-system)). | plan-4, brief schema |
| AOP-L2-2 | Acceptance as a list of checks | keep | Pass or fail, as in [ASVS](https://raw.githubusercontent.com/OWASP/ASVS/master/5.0/en/0x03-What-is-the-ASVS.md). Kinds removed. | scope-1 |
| AOP-L2-3 | Budget and stop | keep | Limits on retries and actions ([OpenAI](https://cdn.openai.com/business-guides-and-resources/a-practical-guide-to-building-agents.pdf)). | cost-1, runtime-12 |
| AOP-L2-4 | Authority stated | keep | Least authority ([OWASP](https://genai.owasp.org/llmrisk/llm01-prompt-injection/)). | core-2, plan-4 |
| AOP-L2-5 | Refs, no document over 1024 bytes | remove | No source for the number. | plan-4 |
| AOP-L2-6 | Report by schema, summary 280 characters | rewrite | Content stays, length limit goes. | plan-6, report schema |
| AOP-L2-7 | Usage in the report | rewrite | Filled by a program, never by the agent. | runtime-14 |
| AOP-L2-8 | Idempotency key | keep | A repeated call must not act twice ([AWS](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/)). | runtime-13 |
| AOP-L2-9 | verify.tool and tool_gap | remove | A field of one tracker. | none |
| AOP-L2-10 | No done without evidence | keep | 37.24% of sampled reports held an unfaithful claim ([study](https://arxiv.org/abs/2611.25760)). | core-4, report schema |
| AOP-L2-11 | Exceptions with five fields | rewrite | Simpler: what was not checked, and why. | core-4, report schema |
| AOP-L2-12 | Value, language list, reuse | remove | House rule of one organisation, with a fixed list of languages. | profile |
| AOP-L3-1 | `fields` on read tools | rewrite | Good practice for tool builders, SHOULD. | runtime-11 |
| AOP-L3-2 | `since` on read tools | rewrite | Same. | runtime-11 |
| AOP-L3-3 | Large result as a handle | keep | Keeps output out of the context. The size is up to the runtime. | runtime-10 |
| AOP-L3-4 | Conventions for handles | remove | Detail of one implementation; a file does the same. | runtime-10 |
| AOP-L3-5 | Typed tool API on demand | rewrite | Merged with the tool index. | runtime-6 |
| AOP-L3-6 | Smallest load first | keep | Same as loading only what is needed ([source](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)). | core-6 |
| AOP-S-1 to S-4 | Admission-control scheduler | remove | A product feature, not a rule for work. | none |
| AOP-F-1 | Facts with hash and expiry | rewrite | One owner, a source and a date of the last check; the hash goes. | runtime-17 |
| AOP-F-2 | Reference facts by key | keep | A copy drifts. | data-2 |
| AOP-F-3 | Expired fact marked stale | keep | Agents follow stale files ([study](https://arxiv.org/abs/2610.30571)). | runtime-17, learn-3 |
| AOP-F-4 | Deny a second owner | remove | Follows from one owner. | runtime-17 |
| AOP-M-1 | Publish four metrics | rewrite | They moved into the benchmark, next to accepted results. | benchmark |
| AOP-M-2 | Baseline and tolerance 5% | rewrite | No source for the 5%. Compare on the same tasks, with the spread. | cost-4, benchmark |
| AOP-M-3 | Baselines only improve | remove | Punishes honest measuring. | none |
| AOP-M-4 | Metrics from logs | keep | An agent cannot know its own use. | runtime-14 |
| AOP-M-5 | Efficiency targets | remove | Derived from one deployment. | none |
| AOP-C-1 | AGENTS.md | keep | An open format read by many tools ([AGENTS.md](https://github.com/agentsmd/agents.md)). | README |
| AOP-C-2 | MCP mapping | rewrite | Shorter. | runtime-2 |
| AOP-C-3 | Guards also inside code execution | keep | Code must not be a way around a limit. | runtime-5 |

The ten rules of the old constitution:

| Rule | Verdict and new place |
|---|---|
| 1 Act within the contract | rewrite: core-2 |
| 2 No secrets, no invention | split: core-8, core-4 |
| 3 Done means checked | keep: core-4; "build the missing verifier" removed, a judgement of one team |
| 4 Least context | keep: core-6 |
| 5 Denial is data | rewrite: core-7 |
| 6 Stay in the budget | move: cost-1 |
| 7 Facts from one source | move: data-2 |
| 8 Irreversible needs authority | keep: core-2 |
| 9 Precedence | rewrite: core-9 |
| 10 Pick work by value over cost | remove: which work to do is the choice of the principal |

## Sources we could not use

- The texts of ISO/IEC/IEEE 29148, ISO/IEC 25010 and ISO 24495-1 are not free to read. We cite none of them.
- ITIL 4 is not public. For change types we cite a third-party page on ITIL v3, and only for the idea of pre-approved changes.
- DORA results come from surveys. They show what goes together, not what causes what.
