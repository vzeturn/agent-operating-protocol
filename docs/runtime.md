# What the tools around the agent should do

Version 0.202612.1

For people who build or configure the environment in which agents run. You do not need this page to use the rules; each point moves work from the model to a program. A program costs no tokens and cannot be talked round.

| Id | Requirement | Test | Source |
|---|---|---|---|
| runtime-1 | A rule that a program can decide from the call itself runs as a guard before the call. It is not repeated in the text the model loads. | Search the loaded text for each guarded rule. | [OWASP LLM06](https://genai.owasp.org/llmrisk/llm062025-excessive-agency/) |
| runtime-2 | A denial comes back as a tool result with the rule, the reason and the change that would be allowed, or who can allow it. In MCP: `isError: true` with structured content. | Trigger each denial and read the result. | judgement |
| runtime-3 | A guard gives the same answer for the same input, and has at least one test that allows and one that denies. | Run the tests. | judgement |
| runtime-4 | Each decision and each rewritten input is logged, without secrets or personal data. | Scan the log of a test run. | [OWASP agentic](https://genai.owasp.org/download/52117/?tmstv=1765059207) |
| runtime-5 | Guards also cover calls made from code that the agent runs. | Make a forbidden call from code. | judgement |
| runtime-6 | Tools and skills appear with a name and a short description. Schemas and full texts are loaded on use. | Read the first request of a task. | [Agent Skills](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices.md) |
| runtime-7 | The start of the prompt stays byte for byte the same during a task: no clock, counter or state in it. | Compare two requests of one task. | [Prompt caching](https://platform.claude.com/docs/en/build-with-claude/prompt-caching.md) |
| runtime-8 | A worker starts with the core, its brief and the tool index, not with the history of the coordinator. | Read the first request of a worker. | [Subagents](https://www.anthropic.com/engineering/multi-agent-research-system) |
| runtime-9 | A waiting agent is woken by the event or its deadline. An unchanged status is not sent. | Count requests during a wait. | judgement |
| runtime-10 | A large result goes to a file or a handle, with its size and a way to read a part. | Produce a large result. | [Context engineering](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents) |
| runtime-11 | Read tools should let the caller choose fields and ask for changes since the last call. | Read one field of a large record. | judgement |
| runtime-12 | The runtime enforces limits on tokens, time, money and repeated failures, and hands back what exists. | Set a low limit and start a task. | [OpenAI](https://cdn.openai.com/business-guides-and-resources/a-practical-guide-to-building-agents.pdf) |
| runtime-13 | A task or an action with an outside effect carries a key. The same key never acts twice. | Send it twice. | [AWS](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/) |
| runtime-14 | Use of tokens, time and money is filled in by a program, never by the agent. | Compare with the bill. | judgement |
| runtime-15 | A report with status done is refused when a check has no evidence, failed or was not run. | Validate the examples in `conformance/invalid/`. | [Study](https://arxiv.org/abs/2611.25760) |
| runtime-16 | The target system decides on access. An agent has its own identity with the least rights. | Try a forbidden action with the guard switched off. | [OWASP LLM06](https://genai.owasp.org/llmrisk/llm062025-excessive-agency/) |
| runtime-17 | A stored fact has one owner, a source and the date of its last check. After its review date it is returned marked as stale. | Read a fact past its date. | [Study](https://arxiv.org/abs/2610.30571) |
| runtime-18 | A person can stop an agent or switch off one tool at once. | Do it during a test run. | [OWASP agentic](https://genai.owasp.org/download/52117/?tmstv=1765059207) |

The machine forms of a brief, a report and a profile are in `schemas/`. They are optional: plain text with the same content is as good for a model, JSON is for programs that check it.
