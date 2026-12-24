---
description: Explains what link and status do, what they never change, and how to undo a link.
audience: Whoever connects a tool, or changes these commands
keywords: [unlink, backup, dry-run]
---
# `link` and `status`

Each tool has its own file that says which helper to call. Setting up five tools by hand means finding five files and
five formats, so `link` writes those lines once on each computer. After that, the tools call the helper by themselves.

## `link [tool...] [--dry-run]`

Without a name, it links every tool with a section in the [settings](settings.md), except [kubectl](kubectl.md).

- **It [only adds](../decisions/link-only-adds.md).** When a file already has another value in the same place, it stops
  and names it.
- **It stops at the first problem.** The tools before that one stay linked.
- **It makes a backup** beside each file before a change, with `.bak-` and the date in its name. Git's file has none,
  because Git itself makes that change.
- **It follows symlinks**, so a file from a dotfiles repository stays a link to it.
- **Running it again** changes nothing when all is linked. After a new entry in the settings, it adds what is missing.
- **`--dry-run`** says what it would touch and changes nothing.

To undo a link, delete its lines by hand. The page of each tool shows them.

## `status [tool...]`

It prints one line per tool:

```
docker    linked
pnpm      unlinked
```

- `linked` means that the tool has every line that `link` would add. After you add a second cluster, kubectl is
  `unlinked` until you link it again.
- `unlinked` is an answer and not an error, so the exit code is 0. It is 1 when a file cannot be read.
- It only reads files, so it works offline and says nothing about access to AWS. An early version asked AWS for a
  credential for each tool, which was slow and could open a browser.
