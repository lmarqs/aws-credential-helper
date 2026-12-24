---
description: Maps the kinds of page in docs/, which one owns a fact, and where a new fact goes.
audience: Whoever reads or writes a page about aws-credential-helper
---
# Documentation

Each fact lives on one page, and other pages link to it. The code shows how something works, so these pages hold what
the code cannot show.

## Find a page

| You want to | Read |
| --- | --- |
| Install the program and connect your tools | [README](../README.md) |
| Know what a command, a setting or a tool's helper does | [Features](features/README.md) |
| Build the program, add a tool or make a release | [Development](development.md) |
| Know the rules for the code | [Coding standards](standards.md) |
| Know how the parts of the code fit together | [Architecture](architecture.md) |
| Know why the program is built this way | [Decisions](decisions/README.md) |
| Know what a word means here | [Glossary](glossary.md) |

## Add a fact

Ask which question the fact answers, not which subject it is about. The AWS login is an example:

| Question | Page |
| --- | --- |
| How do I set a profile for the first time? | [README](../README.md#set-it-up) |
| Which login wins when there are two? | [A feature](features/login.md) |
| Which folder holds the calls to AWS? | [Architecture](architecture.md#parts) |
| Why does the program never sign in? | [A decision](decisions/use-the-login-that-the-shell-has.md) |
| What does "login" mean? | [Glossary](glossary.md) |

These facts often land on the wrong page:

- **A limit of one tool** is not a decision, because there was no alternative. It belongs on the page of that tool.
- **A small choice**, such as what `status` prints, is not a decision, because one change can undo it. Its reason
  belongs on the feature page.
- **A reason for one line of code** belongs in a comment beside that line.
