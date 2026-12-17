# AOP conformance

A system conforms to AOP v0.3 at a level when every MUST requirement of the level passes its **Test** line in spec/spec-v0.md. Levels are cumulative.

| Level | Requirements | Adds |
|---|---|---|
| Core | AOP-L0-*, AOP-L2-*, AOP-M-1, AOP-M-4 | constitution, contracts, reports, measured usage |
| Guarded | Core + AOP-L1-*, AOP-F-*, AOP-C-* | policy as code, single-source facts, MCP/AGENTS.md profile |
| Efficient | Guarded + AOP-P-*, AOP-R-*, AOP-O-1, AOP-L3-*, AOP-S-*, AOP-M-2, AOP-M-3, AOP-M-5 | prefix and round-trip budgets, projection, scheduler, ratchet targets |

## Checklist

- [ ] `wc -c spec/constitution.md` <= 1024 and its SHA-256 appears in every Report (AOP-L0-1, AOP-L0-4).
- [ ] Privacy scan of always-loaded text and published documents reports 0 matches (AOP-L0-3; command below).
- [ ] `node validate.mjs` exits 0: schemas compile, examples validate, negative examples are rejected, fact ids match, every requirement has Rationale and Test.
- [ ] Every guard has an allow and a deny fixture in the test suite (AOP-L1-5).
- [ ] Guard decision log present; rejection rate computable (AOP-L1-6).
- [ ] First request of each reference task captured; prefix <= 16 KiB (<= 8 KiB for Efficient) (AOP-P-1).
- [ ] Index entries <= 160 bytes; server instructions <= 256 bytes (AOP-P-2).
- [ ] Prefix hash identical across the round trips of a task (AOP-P-3).
- [ ] A 10-minute wait costs <= 1 round trip; status events <= 512 bytes (AOP-R-2, AOP-R-3).
- [ ] Read tools accept `fields` and `since`; large results come back as handles (AOP-L3-1..3).
- [ ] Load above capacity yields `queued`, never a rejection (AOP-S-1).
- [ ] Metrics published and baselines stored; the ratchet check runs on every policy, constitution, tool or routing change (AOP-M-1..3).

## How to measure

Reference task set: at least 20 tasks representative of the system's work, each with a TaskContract whose acceptance checks are runnable offline. Run the set before and after a change; compare the four AOP-M-1 metrics.

| Metric | Formula | Source |
|---|---|---|
| Tokens per accepted task | sum(tokens_in + tokens_out) of all tasks / count(accepted) | Reports (usage) |
| Weighted cost per accepted task | sum(fresh x 1 + cache_write x 1.25 + cache_read x 0.1 + output x 5) / count(accepted); weights are the provider's price ratios | Reports + provider usage |
| Round trips per accepted task | sum(round_trips) / count(accepted) | Reports |
| Rejection rate | (guard denials + failed acceptance runs) / (tool calls + acceptance runs) | guard log + Reports |
| Wall time per accepted task | p50 and p95 of wall_ms over accepted tasks | Reports |
| Initial prefix | bytes of the first request before task content | request capture |
| Prefix replay share | context_bytes_initial x round_trips / total input bytes | request capture |

Failed and abandoned tasks count in the numerators and not in the denominators: waste is charged to accepted work.

Ratchet file (one per system, committed):

```json
{ "aop_version": "0.3", "reference_set": "sha256:<digest of the task set>", "tolerance": 0.05,
  "baseline": { "tokens_per_accepted": 0, "round_trips_per_accepted": 0, "rejection_rate": 0, "wall_ms_p95": 0, "prefix_bytes": 0 } }
```

A change passes when no metric is worse than baseline x (1 + tolerance) and the baseline file only moves in the improving direction.

## Privacy scan

Run on everything that is always loaded or published (paths are examples):

```sh
rg -n -i -e '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}' \
  -e '\b(\d{1,3}\.){3}\d{1,3}\b' -e '/(Users|home)/[^/ ]+' -e '[A-Za-z]:\\Users\\' \
  -e '(sk|pk|ghp|gho|xox[abp]|AKIA)[-_A-Za-z0-9]{8,}' -e '-----BEGIN [A-Z ]*PRIVATE KEY' \
  spec/ schemas/ examples/ conformance/ README.md
```

Add the names of your own organisations, customers, people and hosts as extra `-e` patterns from a list kept outside the published tree. Expected result: no output, exit code 1. Example domains under `example.com` (RFC 2606) are allowed.
