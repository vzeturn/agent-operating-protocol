# Agent Operating Protocol (AOP) 0.202612.1

Working rules for AI agents that build and run software. For any model, any tool and any team.

An agent loads one short text (under 500 tokens). It holds nine rules and a list of thirteen modules. The agent reads a module only when the work calls for it: `test` before testing, `data` before touching stored data, and so on.

Each rule has a reason, a way to check it, and a link to its source, or the honest note "judgement". See [why each rule is here](docs/rationale.md).

**Status.** The rules come from published practice. We have not yet shown that agents work better with them; the [benchmark](benchmark/README.md) for that is open and has not run yet. Until it has, this is generation 0.

## Start in five minutes

In your project:

```sh
git clone --depth 1 https://github.com/vzeturn/agent-operating-protocol /tmp/aop
cp -r /tmp/aop/aop ./aop
cat aop/AOP.md >> AGENTS.md
```

That is all. Tools that read [AGENTS.md](https://agents.md) pick it up in the next session. If your tool reads another file, such as `CLAUDE.md` or a rules directory, add the text to that file instead.

**See that it works.** Start a new session and ask: "Which aop file do you read before you change the database, and what does it say about backups?" The agent should open `aop/data.md` and answer that a backup must be restored elsewhere and read before a step that cannot be undone.

**Then add what is yours**, in the same file below the AOP text: what agents may do alone, what needs your yes, and the commands for check, test, release and undo. The [example profile](examples/small-team.profile.json) shows all of it on one page. Without a profile agents follow the core and ask before anything that cannot be undone, costs money or reaches outsiders.

**To remove it**, delete the text and the directory.

## What changes: one example

You write: "The invoice total is wrong when there is no discount."

1. The agent reads `aop/scope.md`. It writes down the result and three checks, and sizes the work as small. Because an invoice is about money, an independent review is needed all the same.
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

`npm install && npm test` needs Node 20 or later. It checks the form of each rule, the token limits, the coverage, the examples and that one version stands everywhere.

License: MIT.
