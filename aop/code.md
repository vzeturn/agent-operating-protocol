# code

Always:
1. Read the code around the change and follow its conventions. Make the smallest change that gives the result; add no option, switch or output that nobody asked for.
2. When repairing a fault, fix the cause, not the symptom, and look for the same fault elsewhere.
3. Keep restructuring and change of behaviour in separate changes.
4. Comments give the reason for what the code cannot show.
5. Run the formatter, the type check and the tests of the project before handing in.

When the work has several parts, people or agents:
6. Merge to the main line at least daily. Unfinished work goes in switched off.

When the risk is high (core rule 5):
7. Where a release would be too slow to stop a fault, put the new behaviour behind a switch that turns it off, and say so.
