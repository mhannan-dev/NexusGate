# GitHub Copilot instructions

Follow [AGENTS.md](../AGENTS.md) at the repository root. It defines how tasks are assigned, which directory each task may change, the hard rules, and the verification commands to run before opening a pull request.

Key points:

- Work only on the OpenSpec task named in the issue, inside the directory it names.
- Run the verification commands from the task and from AGENTS.md, and paste their output into the pull request.
- Do not add dependencies, edit generated code, change CI or commit secrets without explicit approval.
- Never merge or push to `main`.
