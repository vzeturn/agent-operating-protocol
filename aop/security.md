# security

Always:
1. Check input where it enters the system. Keep data apart from commands: parametrised queries, encoded output.
2. Keep secrets in a secret store and out of code, logs, prompts and messages. Replace a secret that leaked; deleting the text is not enough.
3. Use made-up data in tests and examples. Use masked real data only where made-up data cannot show the fault.

When the work has several parts, people or agents:
4. Before adding a dependency or an agent tool, check its source, its maintenance and what it may reach. Pin the version and scan it.

When it touches money, personal data, permissions, keys, stored data or a public interface, or cannot be undone:
5. Before building, ask who could misuse this, how, and what stops them. Test each answer.
6. Refuse by default and give each part the least access it needs, for the shortest time. The system enforces this, not the prompt.
7. Never let one agent have private data, untrusted content and a way to send data out at the same time. Remove one, or put an approval before sending.
