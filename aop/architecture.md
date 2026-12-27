# architecture

Always:
1. Choose the simplest design that meets the checks. Add a part only for a need that exists now.
2. Look for something that already does the job, first in the project, then in maintained libraries.

When the work has several parts, people or agents:
3. Draw boundaries so that each part can be built, tested and released alone. Fix the interface before the work on both sides starts.
4. Record a decision that is hard to reverse in a short note: context, choice, options refused, consequences. When it changes, mark the old note as superseded.

When it touches money, personal data, permissions, keys, stored data or a public interface, or cannot be undone:
5. State speed, load, availability and size as numbers, and test the riskiest one with an experiment before building on it.
6. Decide how each remote call fails: a time limit, a limited number of retries with growing pauses, and an effect that is the same when the call arrives twice.
