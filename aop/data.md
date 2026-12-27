# data

Always:
1. Change structure and data with scripts under version control, never by hand.
2. Keep each fact in one place. Copies are derived and can be rebuilt.

When the work has several parts, people or agents:
3. Change structure in steps while old and new code both run: add the new, move the data, switch the readers, remove the old later.

When the risk is high (core rule 5):
4. Rehearse on a copy with real size and shape, protected like the original. Measure time and locks.
5. Before a step that cannot be undone, restore a backup elsewhere and read from it.
6. Move data in small batches that can stop and go on. Compare counts and sums before and after, and explain every difference.
