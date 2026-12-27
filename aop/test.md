# test

Always:
1. Take the expected result from the requirement, not from what the code does now.
2. A repair comes with a test that fails without it.
3. Never weaken, skip or delete a test to make it pass. If the test is wrong, say why and correct it in the open.
4. Use the result as its user does: call it, open it, run it.
5. An unstable test, whose result changes while the code does not, is itself broken: repair it.

With several parts or agents:
6. Run the tests of the changed part and its callers while working, the whole suite once on the final version. After a failure rerun what failed.

When a fault is costly or cannot be undone:
7. Prove that the tests catch the fault they are for: put the fault in and see them fail.
