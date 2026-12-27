# Contributing

1. **Find the place first.** The table "How a change comes in" in [docs/architecture.md](docs/architecture.md) says where a remark belongs. Most remarks change a check, a value or a profile, not a rule.
2. **Change `rules/`, never `aop/`, `docs/coverage.md` or `docs/rationale.md`.** These are generated: `npm run build`.
3. **A rule needs** one instruction, a reason, a check, and a source you have opened: its page in `rules/sources.json`, and in the rule a short exact quote that supports this very rule, not only its topic. `npm run sources` opens the pages and looks for the quotes. Without such a quote set `"judgement": true`.
4. **Text for agents** is neutral: no vendor, model, language, organisation, date or quotation.
5. **A module that is full stays full.** To add a rule, remove or merge one.
6. **"Better" needs a number** from the [benchmark](benchmark/README.md), with all runs, also those that went against the change.
7. `npm test` must pass. Commits follow Conventional Commits. No personal data, hosts, accounts or keys.
8. A new release gets a new count, or a new month, in `package.json`, README, changelog, runtime page, schemas and examples. The validator names each place you missed.

Contributions are under the MIT License.
