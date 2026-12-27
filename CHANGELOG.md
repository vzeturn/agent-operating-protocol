# Changelog

From 0.2612.1 on, a version is X.YYMM.Z: generation, year and month, count within the month. The generation goes to 1 when the benchmark has shown an effect.

## 0.2612.1

- The rules are rewritten for any team, model and tool. Names, stack lists and targets of a single organisation are gone.
- New structure: a core with an index, thirteen modules read on demand, a profile for what is local. The set of layers and modules is closed.
- Each rule has a reason, a check and a source with the words that support it, or is marked as judgement. `npm run sources` opens the sources and looks for those words. Text for agents is generated from `rules/`.
- A benchmark with twelve tasks and a runner is ready in `benchmark/`. One model passed 48 of 48 runs without any rules and 48 of 48 with these rules, for 27% more money. The tasks are too easy to show a gain, and no gain has been shown.
- Risk is judged by the harm a fault could do, not by the topic. In a trial of a draft the topic made a name on a label "personal data" and brought in a review; on another task such a review led to a repair that lost part of the request. A repair now follows only from the request, a required check or a leak, and the original request is checked again after it.
- The core no longer calls for a second agent on its own. The principal or the profile asks for the independent review, and it is one round. The example profile names the work that always gets one: money, customer data, permissions, keys, migrations, irreversible work. **Keep that line when you write your profile.**
- The first text with these rules did worse than no rules on one task: a safeguard took away what was asked for, or stood at one source while another leaked, and the report said done. Seven rules were rewritten for that: protect where data leaves, keep the rest of the request, and call nothing done that lost a part.
- An installer in `install/` writes the rules into a project or a home directory, shows the change first with `--dry-run`, and can undo and remove it.
- A small shop in `examples/shop` shows a profile, a project file and one repair from start to end.
- Known, for the next version: three wordings can be read two ways. A review that is itself an acceptance check is not repeated after its findings are repaired (review); a switch is asked for in one dangerous case although no unrequested switch is allowed (code); the release module speaks of "the review" where none may have been asked for.
- Of the 56 requirements of 0.3, 20 are kept, 19 rewritten and 17 removed: [docs/migration.md](docs/migration.md).
- Schemas: brief, report and profile replace task-contract, report and fact. Documents valid under 0.3 are not valid now.
- The validator checks sizes, coverage, duplicates, neutral wording, links and one version everywhere. `npm run faults` plants a fault for each check and shows that it is caught.
- The size of a text has a guide value (core 500 tokens, module 600). Above it the validator warns, above twice the value it refuses. It counts for the tokenizer that gives the most. The core is at 569 by that count.

## 0.3.0 (2026-12-17)

- L0 constitution replaced by the v0.3 text (10 rules, 865 bytes, limit unchanged at 1024): done means every acceptance check ran and passed, a missing verifier is built and never waived, a guard denial is data, and work is picked by estimated value over cost. New requirement AOP-L0-6.
- TaskContract schema aligned with the reference implementation: required `goal`, `acceptance`, `budget`, `authority`, `value` `{metric, estimate, unit}` and `stack` `{language, scope, exception?}` (`language` is one of 13 values, including `javascript`, `csharp`, `sql`, `java` and `shell`; example `examples/dedup-export.contract.json`); optional `refs` and `reuse`; `budget` needs at least one of `tokens`, `wall`, `wall_ms`, `money`; each acceptance check requires `verify` `{tool}` with optional `tool_gap` `{request_upgrade}`; reuse and language-exception rules for new work. `aop_version`, `task_id` and the capability lists are removed from the contract. New requirements AOP-L2-9 and AOP-L2-12.
- Report: new `evidence` `{criterion, kind, ref, result}` and `exceptions` `{criterion, why, substitute_evidence, risk, follow_up}`; `done` requires evidence for every criterion. New requirements AOP-L2-10 and AOP-L2-11.
- Schema ids move to 0.3; the negative conformance examples are rebuilt so each fails for one named reason. 56 numbered requirements.

## 0.2.0 (2026-12-17)

- Version number reserved for the intermediate revision of the reference constitution and schemas; it was not published separately. All changes between 0.1.0 and 0.3.0 are listed under 0.3.0.

## 0.1.0 (2026-12-05)

- First public draft of the Agent Operating Protocol: L0 constitution (754 bytes), L1 policy as code, L2 TaskContract and Report, L3 context on demand, prefix and round-trip budgets, admission-control scheduler, single-source facts, mandatory metrics with ratchet and efficient-profile targets; 51 numbered requirements.
- JSON Schemas (2020-12): task-contract, report, fact. Examples and negative conformance examples.
- `validate.mjs`: schema, example, constitution-size, fact-digest and requirement-structure checks.
