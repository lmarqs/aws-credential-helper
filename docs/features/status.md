---
description: Explains what linked and unlinked mean, and what status does not check.
audience: Whoever checks a computer's setup, or changes this command
keywords: [exit code, offline]
---
# `status`

`status` says whether each tool is connected to the helper:

```
docker    linked
pnpm      unlinked
```

It covers every tool with a section in the [settings](settings.md), or only the ones you name.

## What the words mean

- **`linked`**: the tool has every line that [`link`](link.md) would add.
- **`unlinked`**: at least one is missing. After you add a second cluster, kubectl is `unlinked` until you link it
  again.

`unlinked` is an answer and not an error, so the exit code is 0. It is 1 when a file cannot be read.

## What it does not check

It says nothing about access to AWS, because it only reads files. An early version asked AWS for a credential for each
tool, which was slow and could open a browser. To check access, use the tool itself.
