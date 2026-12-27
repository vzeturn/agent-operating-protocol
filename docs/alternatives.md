# Alternatives, and what they do better

Read on 27 December 2026. "Loaded at the start" is counted in bytes in the downloaded repositories: names and descriptions of all skills, commands or agents, plus text that a hook or an instruction file puts into each session. It is not measured in a running session. What you load depends on what you install. Tell us when an entry is out of date.

| Rule set | Loaded at the start | Better than AOP at | What we did with it |
|---|---|---|---|
| [Spec Kit](https://github.com/github/spec-kit) | 1.1 KB | Ready templates and commands from specification to tasks | Not taken in: AOP says what a brief must hold, not how to write the documents. The two work together. |
| [Superpowers](https://github.com/obra/superpowers) | 6 KB | Detailed step-by-step skills for test-first work and debugging; installs as a plugin; tests that its skills are triggered | Taken in: evidence before claims. Not taken in: fixed steps for every task, because the size of the work should decide. |
| [BMAD Method](https://github.com/bmad-code-org/BMAD-METHOD) | 12.9 KB | Roles and documents for product work before the code | Not taken in: roles cost context. AOP has four roles only. |
| [OpenSpec](https://github.com/Fission-AI/OpenSpec) | 3.9 KB | Specifications of a change to existing code, kept beside it | Not taken in; works together with AOP. |
| [Agent OS](https://github.com/buildermethods/agent-os) | none; commands on call | Finding the conventions a code base already has | Taken in as one line: read the code around the change. Agent OS does it more thoroughly. |
| [12-factor agents](https://github.com/humanlayer/12-factor-agents) | none; a guide | Building an agent product | Taken in partly, in [runtime.md](runtime.md). |
| [Compound Engineering](https://github.com/EveryInc/compound-engineering-plugin) | 8.8 KB | Keeping what was learned for later work | Taken in with a limit: store only what the project does not show, and prefer a check to a text. |
| [GSD Core](https://github.com/open-gsd/gsd-core) | 7.8 KB and more | Running long plans, each part in a fresh context | Taken in: state in files, so that a fresh session can go on. The commands that do it are not. |
| [mattpocock/skills](https://github.com/mattpocock/skills) | 3.7 KB | Questioning a person until a vague wish is clear | Not taken in: AOP looks for the answer first and states an assumption. For a vague wish their way is better. |
| [ECC](https://github.com/affaan-m/ECC) | up to about 168 KB with everything | Breadth: languages, frameworks, tools | Not taken in: belongs in a project, not in a core. |
| [gstack](https://github.com/garrytan/gstack) | 10 KB | **Published measurements** of its skills against the plain model, losses included; a guard against destructive commands | Taken in as the model for our benchmark. AOP has no comparison yet, gstack has. |
| [Kiro](https://kiro.dev/docs/specs/) | not measured; closed product | Requirements, design and tasks built into an editor | Not taken in; a product, not a rule set. |

## What AOP does that we did not find together elsewhere

- Every rule has a link to its source or is marked as judgement.
- It covers stored data, release, incidents and cost, not only planning and coding.
- A program watches the size: it warns above 500 tokens at the start and above 600 for a module, and refuses twice as much.

These are properties, not results. Whether they lead to better work is what the [benchmark](../benchmark/README.md) has to show.

## Evidence against us

- [One study](https://arxiv.org/abs/2602.11988) found that context files for repositories did not generally raise success and cost over 20% more. This is why AOP leaves out overviews of the project and loads modules on demand. It is not proof that this is enough.
- [Another study](https://arxiv.org/abs/2612.28759) found that on the newest models a single agent matched or beat several. AOP therefore starts with one agent.
- gstack compared its review skill with plain requests [on 19 pull requests](https://github.com/garrytan/gstack-evals/blob/main/wiki/board/2026-12-26-geva-995-repaired-review-against-plain-opus/README.md). The skill found 35 serious problems for $1.33 each time, one plain review 25 for $0.46, four plain reviews together 44 for $1.84. Its authors call the result against those four unclear. A plain request is a strong opponent, so our benchmark includes one.
