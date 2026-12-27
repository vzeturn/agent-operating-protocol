# Agent Operating Protocol (AOP) 0.202612.1

Working rules for AI agents that build and run software. For any model, any tool and any team.

An agent loads one short text, the core (under 500 tokens). It holds nine rules and a list of thirteen modules. The agent reads a module only when the work calls for it: `test` before testing, `data` before touching stored data, and so on.

Each rule has a reason, a way to check it, and a link to its source, or the honest note "judgement". See [why each rule is here](docs/rationale.md).

**Status.** The rules come from published practice. We have not yet shown that agents work better with them; the [benchmark](benchmark/README.md) for that is open and has not run yet. Until it has, the version starts with 0.

## Start in five minutes

In your project:

```sh
git clone --depth 1 https://github.com/vzeturn/agent-operating-protocol aop-source
cp -r aop-source/aop .
cat aop/AOP.md >> AGENTS.md
rm -rf aop-source
```

Commit `aop/` and `AGENTS.md`, so that everybody on the team works with the same version. That is all. Tools that read [AGENTS.md](https://agents.md) pick it up in the next session. If your tool reads another file, such as `CLAUDE.md` or a rules directory, add the text to that file instead.

**See that it works.** Start a new session and ask: "Which aop file do you read before you change the database, and what does it say about backups?" The agent should open `aop/data.md` and answer that a backup must be restored elsewhere and read before a step that cannot be undone.

**Then add your profile**: what is true for your team only. Copy this below the AOP text, change the values, and write "none, ask" where you have no command:

```markdown
## Our profile

- Principal: product lead. Ask in the task tracker.
- Agents may do alone: branches, commits, merges after review, release of small changes.
- Ask first: new costs, deleting customer data, messages to customers, access rights.
- Commands: check `make check`, test `make test`, release `make release`, undo `make rollback`.
- Always review independently: prices and taxes.
- Limit for one task: 400,000 tokens.
```

Without a profile agents follow the core and ask before anything that cannot be undone, costs money or reaches outsiders. Programs can read the same profile [as JSON](examples/small-team.profile.json).

**To update**, replace the directory `aop/` and the AOP text in `AGENTS.md`; your profile stays. **To remove it**, delete both.

## Four words the rules use

- **Principal**: the person or system the agent works for, often you.
- **Brief**: the task as given to an agent: goal, checks, limits. Your message is one.
- **Profile**: the values of your team, as above.
- **Independent review**: a second agent in a fresh session, or a person, who did not write the change. It costs the tokens of that second session. If there is nobody, the agent says so and you decide.

## What changes: one example

You write: "The invoice total is wrong when there is no discount."

1. The agent reads `aop/scope.md`. It writes down the result and the checks that prove it, and sizes the work as small. Because an invoice is about money, an independent review is needed all the same.
2. It reads `aop/code.md` and `aop/test.md`. It finds the cause, looks for the same fault elsewhere and finds it in the credit note. It adds a test that fails without the repair.
3. A second agent that did not write the change reads `aop/review.md` and tries to break it.
4. You get a short report: what is true now, what was seen for each check, and one open question about old invoices.

The [brief](examples/invoice.brief.json) and the [report](examples/invoice.report.json) of this example are in the repository.

## Which part is for whom

| You want to | Read |
|---|---|
| use the rules | `aop/AOP.md`, nothing else |
| know why a rule exists | [docs/rationale.md](docs/rationale.md) |
| see what is covered, by stage and risk | [docs/coverage.md](docs/coverage.md) |
| build tools around agents | [docs/runtime.md](docs/runtime.md) |
| compare with other rule sets | [docs/alternatives.md](docs/alternatives.md) |
| understand or change the structure | [docs/architecture.md](docs/architecture.md), [CONTRIBUTING.md](CONTRIBUTING.md) |
| come from 0.1 or 0.3 | [docs/migration.md](docs/migration.md) |

## Check this repository

`npm install && npm test` needs Node 20 or later. `npm run sources` opens the sources and looks for each quote. The tests check the form of each rule, the token limits, the coverage, the examples and that one version stands everywhere.

License: MIT.
