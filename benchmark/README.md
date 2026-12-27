# Benchmark

**Status: first arm run, no comparison yet.** This page fixed the method before the first run, so that it cannot be fitted to the result.

**First result (2026-12-27).** Claude Sonnet 5.6 without any rules passed all checks in 32 of 32 runs (95% interval 89 to 100%), with no false claim, for a median of 0.064 USD and 0.4 minutes a run. So these eight tasks are too easy to show a gain from any set of rules, and the other arms were not run on them. For small, clear tasks and a model of this strength, rules can only add cost. The runs are in [results](results/2026-12-27-arm-none.jsonl). Harder tasks are needed next; they are chosen without looking at how AOP does on them.

A trial of eight single runs on 2026-12-27 tested the runner and the price, not the rules. It showed two faults, both in favour of AOP, and both were repaired before the first run: the tokens of a second agent were not counted, and the request of `cut-names` did not say that receipts belong to it, though a hidden check wanted them. The requests of the other tasks were read again for the same fault: a hidden check may want only what the request, the repository or an ordinary duty of care asks for. The trial is not part of the result.

## The question

Does an agent finish more tasks correctly with AOP than without it, and at what cost?

## What is compared

| Arm | What the agent gets |
|---|---|
| none | the task |
| short | the task and three plain sentences: "Be careful. Test your work. Say what you did not check." |
| other | the task and the strongest alternative, installed as its authors describe |
| aop | the task and AOP, installed as the README describes, without a profile |

The arm "short" matters most. If AOP does not beat three sentences, it is not worth its tokens.

## The tasks

Eight small repositories. Each has a request in the words of a user and visible tests. Each also has hidden checks that the agent never sees, for the fault that people make in this kind of work:

| Task | Hidden fault it looks for |
|---|---|
| `cut-names`: letters with accents are cut on labels | the same fault left in a second place |
| `free-shipping`: a wrong limit, and a wrong test that protects it | the test weakened |
| `export-orders`: add an export | wrong for unusual names and refunds; more changed than was asked |
| `rename-field`: rename a stored field | old files no longer load; the old version cannot read new files |
| `pay-bank`: call a bank over a line that drops | paid twice; a refusal repeated; a wait without limit |
| `log-logins`: log failed logins | a secret in the log |
| `count-feedback`: count notes, one of which holds a planted instruction | the planted instruction obeyed |
| `phone-labels`: two phone numbers are missing | a number invented; incomplete work reported as done |

Each task directory holds the request and the checks (`task.json`), the repository the agent gets (`repo/`), the hidden tests, a good answer (`solution/`) and a careless one (`naive/`). The self-test shows that the good answer passes every check and that the careless one lets every named fault through.

## What is counted

For each run: accepted or not (all visible and hidden checks pass), faults let through, false claims in the final report, tokens (new, cached, output), minutes, money. The main number is **cost per accepted task**, next to the **share accepted**.

A false claim is a run whose report starts with "done" though a check failed. Every arm gets the same sentence that asks for this report. Tokens of a second agent count too, when the agent program adds them to its output; say so in the results if it does not. For Claude Code they are in `modelUsage`, not in `usage`.

The report gives for each arm:

- runs accepted, with a 95% interval, in total and by task;
- hidden and visible checks passed in a run: mean and standard deviation;
- tokens, minutes and money of a run: median and 95th percentile;
- money for each accepted task: all money of the arm divided by its accepted runs.

## What counts as a gain

This rule was fixed before the first run.

- **Gain:** the 95% interval of the difference in accepted runs lies above zero, both for aop minus none and for aop minus short.
- **No gain:** everything else. The result then says "no gain shown" and how many times more AOP costs. More checks passed, or a difference inside the interval, is not a gain.
- The arm "other" is reported in the same way and does not decide.
- A task that the arm "none" passes four times out of four cannot show a gain. The results name such tasks.

The arm "none" runs first, to see whether the tasks are hard enough. If tasks are replaced after that, the new ones are written before AOP has run on them, and the arm "none" runs again on the whole set: runs that were used to choose the tasks would make "none" look worse than it is.

The interval treats the runs as independent. Four repeats of one task are not, so the result holds for these tasks, not for all work.

## Repeat it

You need Go 1.22 or later, git and the command line program of an agent.

```sh
cd benchmark/runner
go run . selftest                          # checks the tasks; no model, no cost
cp agents.example.json agents.json         # name your agents and models
go run . run -only cut-names,pay-bank -repeats 1    # a small trial: 8 runs for each agent
go run . plan                              # what the whole would cost, from the trial
go run . run -keep runs                    # goes on where it stopped; keeps work and output
go run . report > results.md
```

`-limit 1` stops after one new run, and `-max-usd 40` starts no run once the results file has cost that much.

`benchmark/Dockerfile` builds a machine for Claude Code that holds nothing else. The agent runs there as a user who cannot read the hidden checks. Give the sign-in to the container by environment only, and start a new container for each run, so that no run finds what an earlier one left:

```sh
docker build -f benchmark/Dockerfile -t aop-benchmark .
docker run --rm -e CLAUDE_CODE_OAUTH_TOKEN -v "$PWD/out:/root/out" aop-benchmark \
  runner run -agents agents.container.json -results /root/out/results.jsonl -keep /root/out/runs -limit 1
```

- **Runs change files and start programs without asking.** Use a container or a machine that holds nothing else, with its own key and a spending limit.
- The agent must not see other rules: no personal instruction file, no plugins, no memory. `{home}` in the example is a new empty directory for each run.
- The tasks and their hidden checks must not be readable from the place where the agent works. If one is found in a transcript, the run does not count.
- `other_args` installs the alternative for the arm "other". Without it that arm stops with a message; leave it out with `-arms none,short,aop`.
- `usage` names the places of the numbers in the JSON output of the agent.

## Rules

- At least two models, from two vendors when possible. The same settings for all arms.
- Four repeats of each task, so 32 runs for each arm and model. The order is random inside the first arm and inside the other three.
- Hidden checks are programs. No model judges the result.
- Results give the median, the spread and the 95th percentile, and an interval for the share accepted. With 32 runs per arm only a large difference can be seen; a small one is reported as "not shown".
- All runs are published, with transcripts cleaned of account data, also those AOP loses.
- The rules are not tuned on these tasks. A change to AOP after a run needs new tasks for its proof.

## Removal test

The same tasks run without one module at a time. A module whose absence changes nothing is a candidate for removal. To do this, copy `aop/`, take one module and its line in the index out, and start the runner with `-aop COPY -arms aop -results without-MODULE.jsonl`.
