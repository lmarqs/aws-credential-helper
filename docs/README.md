---
description: Maps the kinds of page in docs/, which one owns a fact, and where a new fact goes.
audience: Whoever reads or writes a page about aws-credential-helper
---
# Documentation

Each fact lives on one page, and other pages link to it. The code shows how something works, so these pages hold what
the code cannot show: what a person can expect, and why it is so.

| Kind | A fact belongs here when | A good page |
| --- | --- | --- |
| [README](../README.md) | A person needs it to install, set up or build the program | Works when followed from top to bottom |
| [Features](features/README.md) | It says what a command or a tool's helper does, refuses or needs | Lets a person predict the result without reading the code |
| [Architecture](architecture.md) | It is about how the parts fit together | Names each part and its folder, and what it may depend on |
| [Decisions](decisions/README.md) | It says why the program is built this way, it is hard to undo, and there was a real alternative | Starts with what happened, and shows each alternative at its best |
| [Glossary](glossary.md) | It is the meaning of a word that this project uses in its own way | Gives each concept one name |

## Where a fact goes

Ask which question the fact answers, not which subject it is about. The AWS login is an example:

- How to set a profile for the first time is in the [README](../README.md#set-it-up).
- Which login wins when there are two is a [feature](features/settings.md#which-login-is-used).
- Why the program never signs in is a [decision](decisions/use-the-login-that-the-shell-has.md).
- Which folder holds the calls to AWS is in the [architecture](architecture.md#parts).
- What "login" means is in the [glossary](glossary.md).

## Common mistakes

- A limit of one tool written as a decision, such as pnpm supporting one registry. There was no alternative to choose,
  so it belongs on the page of that tool.
- A small choice written as a decision, such as what `status` prints. One change can undo it, so its reason belongs on
  the feature page.
- A reason for one line of code written as a page. It belongs in a comment beside that line.
