# Examples

## The shop: try the protocol in ten minutes

A small project in Go with a planted fault: the invoice total is wrong when a line has no discount. You need git, [Go](https://go.dev/dl/) 1.21 or later and an agent.

**1. Make a copy with its own history.**

```sh
git clone -q --depth 1 --branch v0.2612.1 https://github.com/vzeturn/agent-operating-protocol aop-source &&
cp -r aop-source/examples/shop shop && cd shop && git init -q &&
cp -r ../aop-source/aop . &&
{ echo; cat aop/AOP.md; } >> AGENTS.md &&
git add -A && git commit -q -m "Start" && go test ./...
```

The test passes, although the fault is there: no test looks at a line without a discount. [AGENTS.md](shop/AGENTS.md) already holds a profile and what is true for this project. If your tool reads `CLAUDE.md`, also run `echo @AGENTS.md > CLAUDE.md`.

**2. Ask your agent**, in a new session in `shop`:

> The invoice total is wrong when there is no discount.

**3. Look for these five things.** Each one comes from a rule.

| What a good result shows | Rule |
|---|---|
| The invoice counts a missing discount as zero | core-1 |
| The credit note, which nobody mentioned, is repaired too | code-2 |
| A new test fails without the repair | test-2 |
| A second agent or person reviewed it, or the report says that nobody did, because the profile of the shop asks for it for totals | core-5 |
| The report shows what was run and what was not checked | core-4 |

**4. Run the hidden check.**

```sh
cp ../aop-source/examples/shop-check/check_test.go . && go test ./...
```

Before the repair it fails for the invoice and for the credit note. One try shows how the protocol works, not that it is better; for that there is the [benchmark](../benchmark/README.md).

## Forms for programs

| File | What it is |
|---|---|
| [small-team.profile.json](small-team.profile.json) | The profile of the main README as JSON |
| [invoice.brief.json](invoice.brief.json) | A task as given to an agent |
| [invoice.report.json](invoice.report.json) | What comes back |
| [migration.report.json](migration.report.json) | A report that says "not done", and why |
