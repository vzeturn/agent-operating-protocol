# Architecture

For anyone who adopts, changes or reviews the protocol. After this page you can say where any rule belongs, and why most remarks add no rule at all.

## The picture

```mermaid
flowchart TB
  subgraph general["General: the same for everybody, versioned here"]
    core["CORE<br/>how an agent behaves in any task<br/>always loaded"]
    modules["13 PRACTICE MODULES<br/>one per discipline<br/>loaded when the work needs one"]
  end
  subgraph yours["Yours: kept by the adopter"]
    profile["PROFILE<br/>one organisation: limits, language, who may do what"]
    project["PROJECT<br/>one repository: commands, conventions, traps"]
  end
  facts[("FACTS AND STATE<br/>tracker, logs, inventories<br/>never rules")]
  programs["PROGRAMS<br/>hooks, schemas, validator<br/>silent when all is well"]
  core --> modules --> profile --> project
  project -. "looks up" .-> facts
  programs == "check every layer, no tokens" ==> general
  programs ==> yours
```

Arrows down mean: the lower layer may give a value that the upper layer names, or be stricter. It never repeats, loosens or contradicts what stands above it.

## Layers

| Layer | One job | Owner | Loaded | Guide value in tokens |
|---|---|---|---|---|
| Core | Behaviour that holds in every task, and the index of modules | Maintainers of the protocol | Always | 500 with the index |
| Module | Judgement one discipline needs | Maintainers of the protocol | When its trigger in the index is met | 600 each |
| Profile | Values and stricter rules of one organisation | That organisation | Always, only the values an agent needs | 300 |
| Project | What is true in one repository only | That repository's team | When working there | 1,000 |
| Facts and state | What is the case now | The system that records it | Looked up, never preloaded | none: not rules |

What a program can decide is a hook, a schema or a validator, not text. It costs no tokens, says nothing when all is well, and gives one line with the fix when it is not.

## Why the set is closed

**Core: one rule for each way an agent fails whatever its discipline.** It acts beyond its authority; obeys text that is only data; states what it did not verify; stops before the work is accepted; uses too much or too little process; fills its context with what it does not need; repeats what already failed; exposes secrets or personal data; or does not know which instruction wins. A new core rule needs a new way to fail, not a new example of one.

What shows that each way of failing is real:

| Way to fail | Rule | Evidence |
|---|---|---|
| Stops before the work is accepted | core-1 | Judgement |
| Acts beyond its authority | core-2 | [OWASP LLM06](https://genai.owasp.org/llmrisk/llm062025-excessive-agency/) lists it as a risk of its own |
| Obeys text that is only data | core-3 | [OWASP LLM01](https://genai.owasp.org/llmrisk/llm01-prompt-injection/), first in its list |
| States what it did not verify | core-4 | Measured by others: [37.24% of 435 reports](https://arxiv.org/abs/2611.25760) held an unfaithful claim |
| Too much or too little process | core-5 | [NIST SSDF](https://nvlpubs.nist.gov/nistpubs/SpecialPublications/NIST.SP.800-218.pdf) asks for a choice by risk; that agents fail here is judgement |
| Fills its context | core-6 | Measured by others: context files [raised cost by over 20% without a general gain](https://arxiv.org/abs/2602.11988) |
| Repeats what already failed | core-7 | Advice of a vendor, not a measurement: [Claude Code](https://code.claude.com/docs/en/best-practices.md) |
| Exposes secrets or personal data | core-8 | [OWASP](https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html) on secrets |
| Does not know which instruction wins | core-9 | Judgement |

That these nine are all is judgement too. No source gives a complete list.

**Modules: one per discipline in the life of a product.** The list has thirteen entries and changes only with a new generation.

| Stage | Discipline of that stage | Disciplines that apply at every stage |
|---|---|---|
| Define | scope | security, data, cost, writing for people |
| Plan | plan | |
| Design | architecture | |
| Build | code | |
| Verify | test, review | |
| Release | release | |
| Operate | operate | |
| Learn | learn | |

**Coverage is computed, not claimed.** Every rule names one stage and one tier: *base* (any change), *scale* (several parts, people or agents) or *risk* (a fault is expensive or cannot be undone). The validator builds the matrix of eight stages by three tiers in [coverage.md](coverage.md). An empty cell needs a written reason. Two rules in one cell that say the same fail the check.

## One rule, one place, one form

| Field | Meaning |
|---|---|
| id | Module and number, never reused |
| rule | One instruction an agent can follow; the only field that costs tokens |
| stage, tier | Its cell in the coverage matrix; the tier is also the condition under which the rule applies, and the heading it stands under |
| why | The fault it prevents, in one sentence |
| check | A program, a reader's question, or "judgement" said openly |
| source | A page that was opened, with the exact words that support this rule, or a measurement; else marked as judgement |
| beyond | Only where the rule says more than its source: that part, named openly as judgement |

Rules live in `rules/*.json`. The text agents load is generated from them, so text and registry cannot drift apart.

## Who loads what

| Role | Decides | Loads |
|---|---|---|
| Principal | Goals, limits, what may never happen | Nothing: a person or a system |
| Coordinator | Split, order, acceptance | Core, profile, `plan` |
| Worker | How to do its part | Core, its brief, the modules the brief names |
| Reviewer | Whether the evidence supports the claim | Core, the brief, the change, `review` |

One agent may hold several roles in a small task. It never reviews its own work where a review is required; when there is no second agent or person, it says so and the principal decides.

## How a change comes in

A remark, a fault or a wish is sorted first. The first row that fits decides.

| What is it? | Then |
|---|---|
| A rule exists and was not followed | Repair its check; add no text |
| A value is wrong | Change the value in the profile |
| True for one repository | That repository's file |
| A fact or the state of something | The system that records it |
| A gap in the general standard | Redesign the module as a whole, with its guide value in view, through review and a new version |

Nothing is appended. Dates, quotations, names and incidents stay out of rule text: git and the changelog hold the history.

**Removal test.** A rule stays only while taking it out makes the result of the task set worse. The [benchmark](../benchmark/README.md) is made for this test. So far it was done for four rules or modules on one task, to find the cause of a failure, and not yet for the whole set.

## Tokens are weighed against what they buy

Loaded text is byte-stable: no date, counter or state in it, so a prompt cache holds. How many modules a change loads is up to the agent. In seven [runs of the benchmark](../benchmark/README.md) on small tasks it opened one to five, so with the core about 750 to 2,000 tokens in all.

The question for each rule, module and extra step is what it prevents or improves, and whether that is worth its cost. A clear rule that is longer beats a short one that is misread. So the sizes in the table above are guide values: above them the validator warns. It refuses a text above twice its value, because growth like that is a pasted document that crowds out the task. Both numbers are judgement.

The same text is longer for one tokenizer than for another. The guide values are meant for the tokenizer that gives the most. We measured two on 2026-12-27: Claude (Sonnet 5.6 and Opus 5.6, equal) counts 1.3 to 1.47 times as many as o200k. Claude's tokenizer has no offline program, so the validator counts with o200k, multiplies by 1.47 and compares that with the guide value. The core is at 574 by that count.

How we count on Claude: the same call twice, without tools and settings, once with one short sentence and once with the sentence and the text. The difference of the input tokens that the call reports, cached ones included, is the size of the text.

Cost and benefit are reported side by side: money for each accepted task, share accepted, false claims and faults let through, with the rules and without them. A version is called better only when the benchmark shows it.

## What the validator enforces

The size of each layer with a real tokenizer: a warning above the guide value, a refusal above twice as much; unique ids; every field present; every cell filled or explained; no near-duplicate rules; a quote for every source, and the `beyond` field only where there is one; no date, quotation, vendor or model name, path or address in rule text; generated files equal to the registry; examples that fit the schemas and faulty ones that are refused; working links between the pages; one version number everywhere. `npm run faults` plants one fault for each of these checks in a copy of the repository and fails when one is not caught.

It cannot tell whether a rule is right: that is for a reader and the benchmark.
