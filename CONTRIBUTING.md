# Contributing to AOP

1. Open an issue first for any normative change (new, changed or withdrawn requirement).
2. Every requirement has an id `AOP-<area>-<n>`, one normative sentence with RFC 2119 keywords, a `Rationale:` line and a `Test:` line. Ids are never reused.
3. Claims of improvement need a measurement: name the reference task set and give before/after values of the AOP-M-1 metrics.
4. No personal or environment data: no names of people, organisations, customers, hosts, accounts, local paths, addresses or keys. Use `example.com` (RFC 2606) and role names. Run the privacy scan in conformance/README.md; it must print nothing.
5. `npm test` must pass (schemas compile, examples validate, negative examples are rejected, constitution <= 1024 bytes).
6. A schema change that rejects previously valid documents is a major version; record every change in CHANGELOG.md.
7. Commits follow Conventional Commits. By contributing you license your contribution under the MIT License of this repository.
