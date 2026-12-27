# Hard tasks

**Status: method fixed, no run made yet.** The twelve small tasks of the [benchmark](README.md) are passed without any rules, so they cannot show a gain. This page fixes how harder tasks are run, before the first run.

## The question

Do agents pass more tasks with AOP than without rules, on work that they often fail? And what does it cost?

## The tasks

[SWE-bench Pro V2](https://github.com/scaleapi/SWE-bench_Pro-os), commit `66f92766bba642462d4bbe5479e83f91f9211862`, holds real changes to public projects, each with hidden tests. Its authors name 51 tasks that at least two of five model families failed. We did not choose them and use no others.

- **Order.** The 51 tasks are sorted by the SHA-256 of "`<commit> <task id>`". The [order](hard-order.txt) is fixed; runs follow it from the top.
- **A task drops out** only if, on our machine, its reference answer fails or an untouched repository passes. This is checked without a model, before the task runs. Dropped tasks are named in the results.
- **What we publish:** task ids and result lines. The code of the projects has its own licences, so changes and transcripts are not published.

## A run

- Two arms: no rules, and AOP 0.2612.1 as released (`AOP.md` as `CLAUDE.md`, the rest in `aop/`, no profile). Both arms of a pair run at the same time on the same machine.
- Claude Code 2.1.358 with Claude Sonnet 5.6, in the image of the task, with 2 processors and 6 GB of memory.
- The agent gets the text of the task and the sentence about the report that the [small tasks](README.md#what-is-counted) use too.
- It reaches the address of the model and nothing else, neither the host nor the other agent. Web tools are off. It holds the key it works with, as any agent does.
- It ends at 50 minutes or 2 USD. What is there at that moment is graded.
- Only its change is taken out, applied to a fresh copy of the image and graded there by the tests of the task. A run is accepted if all of them pass.
- A run in which the service refused to answer, the agent program broke down or our runner failed is not valid. It is named in the results with its cost, and only this run is made again.
- If the agent program gives no price at the end, the run counts with its full limit of 2 USD.

These points differ from the authors' own set-up: the sentence about the report, the money limit, and the size of the machine. So our numbers are not comparable with their table, only our two arms with each other.

## First step: three pairs

The first three valid tasks, one pair each, for at most 8 USD in total; a pair starts only if 4 USD are left. **Three pairs cannot show a gain, whatever comes out.** They answer two questions:

1. What do a pair and its time really cost?
2. Why do the runs without rules fail? For each failure we say whether a rule of AOP speaks to it (work left out, a check not run, a claim that is not true) or whether the model could not solve the task. If rules cannot help with these failures, more pairs are a waste.

The three pairs count as the first of the 51 if the comparison goes on, and are never run again to get another result.

## If it goes on

**Gain:** the exact test of McNemar on the pairs gives p < 0.05, two-sided, in favour of AOP. Everything else is "not shown".

**One look on the way, after 16 pairs.** If AOP then leads by fewer than 2 pairs, the comparison stops with "not shown". If p < 0.001 in favour of AOP, it stops with a gain. Otherwise it goes on to all 51.

What the plans can show, computed exactly by `runner power`, with an estimate of 1.80 USD a pair that the first step replaces:

| Passes without → with AOP | 51 pairs: chance to show a gain | cost | With the look: chance | cost on average |
|---|---|---|---|---|
| 60% → 60% | 1.5% | 92 USD | 1.3% | 47 USD |
| 60% → 80% | 50.7% | 92 USD | 45.5% | 76 USD |
| 75% → 75% | 1.5% | 92 USD | 1.2% | 46 USD |
| 75% → 85% | 17.3% | 92 USD | 14.6% | 61 USD |
| 75% → 95% | 76.0% | 92 USD | 67.3% | 80 USD |

The table takes the two runs of a pair as independent. So only a large gain can be shown; a small one would stay unseen.

## Repeat it

You need Docker on linux/amd64, Go 1.25, about 20 GB of disk for each task, a copy of the data set and the program `claude` for linux in a directory of its own. The key is read from the environment. The runner writes it to no file, and takes it out of all it keeps in plain form.

```sh
cd benchmark/runner
CGO_ENABLED=0 go build -o runner .
./runner hard-check -hard <data set>/v2/tasks -only <id>,<id>
CLAUDE_CODE_OAUTH_TOKEN=... ./runner hard -hard <data set>/v2/tasks -only <id>,<id> \
  -tool <directory of claude> -run-usd 2 -max-usd 8 -keep <private directory> -results hard.jsonl
./runner power -pair-usd 1.8
```
