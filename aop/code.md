# code

Always:
1. Read the code around the change and follow its conventions. Make the smallest change that gives the result.
2. Fix the cause, not the symptom, and look for the same fault elsewhere.
3. Keep restructuring and change of behaviour in separate changes.
4. Comments give the reason for what the code cannot show.
5. Run the formatter, the type check and the tests of the project before handing in.

When the work has several parts, people or agents:
6. Merge to the main line at least daily. Unfinished work goes in switched off.

When it touches money, personal data, permissions, keys, stored data or a public interface, or cannot be undone:
7. Put risky new behaviour behind a switch that turns it off without a release.
