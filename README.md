# Agent Operating Protocol (AOP) 0.2612.1

Working rules for AI agents that build and run software. For any model, any tool and any team.

An agent loads one short text, the core (fewer than 600 tokens). It holds nine rules and a list of thirteen modules. The agent reads a module only when the work calls for it: `test` before testing, `data` before touching stored data, and so on.

Each rule has a reason, a way to check it, and a link to its source, or the honest note "judgement". See [why each rule is here](docs/rationale.md).

**Status.** The rules come from published practice. We have not yet shown that agents work better with them; the [benchmark](benchmark/README.md) for that is open. So far it says where they are not needed: on twelve small, clear tasks one current model passed 48 of 48 runs without any rules. With these rules it passed 48 of 48 too, for 27% more money. Two earlier texts did worse on one task and were not released. Until a gain is shown, the version starts with 0.

## Start in five minutes

In your project, with git and a shell:

```sh
git clone -q --depth 1 --branch v0.2612.1 https://github.com/vzeturn/agent-operating-protocol aop-source &&
cp -r aop-source/aop . &&
{ echo; cat aop/AOP.md; } >> AGENTS.md &&
rm -rf aop-source
```

Has your project already a directory `aop/` of its own? Then use the [program](#update-remove-or-do-it-with-one-command) instead: it stops before it overwrites a file that is not from AOP.

Tools that read [AGENTS.md](https://agents.md) pick it up in the next session. If your tool reads another file, such as `CLAUDE.md` for Claude Code, use that name instead, or put the line `@AGENTS.md` into that file.

**Then add your profile**: what is true for your team only. Copy this below the line `<!-- aop:end -->`, change the values, and write "none, ask" where you have no command:

```markdown
## Our profile

- Principal: Product lead; ask in the task tracker.
- Agents may do alone: branches, commits, merges after review; release of small changes; test environments.
- Ask first: new costs; deleting customer data; messages to customers; changes of access rights.
- Commands: check `make check`, test `make test`, release `make release`, undo `make rollback`.
- Always review independently, one round: money, customer data, permissions, keys, migrations, irreversible work.
- Limits: 400,000 tokens per task, an update every 30 minutes.
- Write to people in: English, short sentences.
- Stricter here: No release on Friday after 15:00.
```

**Keep the line about the review.** The core does not call for a second agent on its own; this line does, for work where a fault does lasting harm. What your profile asks for counts as asked for by the project.

Without a profile agents follow the core, get no independent review unless you ask for one, and ask before anything that cannot be undone, costs money or reaches outsiders. Programs can read the same profile [as JSON](examples/small-team.profile.json).

**Last, commit** `aop/` and `AGENTS.md`, so that everybody on the team works with the same version.

**See that it works.** Ask in a new session: "Which file do you read before you change stored data?" The answer is `aop/data.md`.

**Try it on a small project first**, with a planted fault and a check for the result: [the shop](examples/README.md).

### Update, remove, or do it with one command

| | By hand | With the program |
|---|---|---|
| Install | as above | `aop install --dry-run`, then `aop install` |
| Update | Replace `aop/` and everything from `<!-- aop:begin -->` to `<!-- aop:end -->` | the same command from the new version |
| Remove | Delete `aop/` and the lines from `<!-- aop:begin -->` to `<!-- aop:end -->`. Your profile is yours: delete it too if nothing else uses it | `aop remove` |
| Take back the last step | your version control | `aop undo` |

The program needs [Rust](https://www.rust-lang.org/tools/install) once, to be built. It works without network, shows with `--dry-run` what would change, and leaves your own text as it is:

```sh
cargo install --git https://github.com/vzeturn/agent-operating-protocol --tag v0.2612.1 aop
```

For all your projects at once, install into the directory your tool reads everywhere, and then not in the single projects too, or the text is loaded twice. For Claude Code: `aop install ~/.claude --file CLAUDE.md --everywhere`. The directory must exist. Give `aop status`, `aop undo` and `aop remove` the same directory and options.

Install and remove keep a copy of what they replaced in `.aop-backup/`. `undo` uses it and deletes it. After `remove` it stays, so that you can still undo; delete it when you no longer need that.

To hear of a new version, choose Watch, Custom, Releases on the GitHub page. The [changelog](CHANGELOG.md) says what changed.

## Four words the rules use

- **Principal**: the person or system the agent works for, often you.
- **Brief**: the task as given to an agent: goal, checks, limits. Your message is one.
- **Profile**: the values of your team, as above.
- **Independent review**: a second agent in a fresh session, or a person, who did not write the change. It costs the tokens of that second session. If there is nobody, the agent should name the review as not done, and you decide. If your tool cannot start a second agent, open a new session in the same project and write:

  > Read `aop/AOP.md` and `aop/review.md`. Review the change on this branch against the request below. You did not write it. Try it with real cases, change nothing, and say accept or refuse with the evidence. Request: (paste your own first message)

## What changes: one example

You write: "The invoice total is wrong when there is no discount."

1. The agent reads `aop/scope.md`. It writes down the result and the checks that prove it, and sizes the work as small. A wrong total charges customers a wrong amount, and the profile asks for an independent review where money is concerned. For a new label on the same invoice it would not.
2. It reads `aop/code.md` and `aop/test.md`. It finds the cause, looks for the same fault elsewhere and finds it in the credit note. It adds a test that fails without the repair.
3. A second agent that did not write the change reads `aop/review.md` and tries it with real cases, once. The first agent repairs what breaks the request and checks the request again.
4. You get a short report: what is true now, what was seen for each check, and one open question about old invoices.

You can repeat this with [the shop](examples/README.md). A [brief](examples/invoice.brief.json) and a [report](examples/invoice.report.json) of such a task show the forms for programs.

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

`npm install && npm test` needs Node 20 or later. `npm run sources` opens the sources and looks for each quote. The tests check the form of each rule, the size of the texts, the coverage, the examples and that one version stands everywhere.

License: MIT.
