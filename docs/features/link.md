---
description: Explains how link connects tools, what it changes in their files, and how to undo it.
audience: Whoever connects a tool, or changes this command
keywords: [unlink, backup, dry-run]
---
# `link`

`link` writes the lines that make each tool call the helper. Run it once on each computer. After that, the tools call
the helper by themselves.

## Choose the tools

| Command | What it links |
| --- | --- |
| `aws-credential-helper link` | Every tool with a section in the [settings](settings.md), except [kubectl](kubectl.md) |
| `aws-credential-helper link docker uv` | Only the tools you name |

With `--dry-run`, it says what it would touch and changes nothing.

## What it does to your files

- **It [only adds](../decisions/never-remove-user-settings.md).** It never removes or replaces a line.
- **It makes a backup** beside each file before a change, with `.bak-` and the date in its name. Git's file has none,
  because Git itself makes that change.
- **It follows symlinks**, so a file from a dotfiles repository stays a link to it.

## When it stops

It stops when a file already has another value in the same place, and names it. The tools before that one stay linked,
so fix the problem and run it again.

## Run it again

It adds only what is missing, such as after a new entry in the settings.

## Undo it

Delete the lines by hand. The page of each tool shows them:
[Docker](docker.md#what-link-adds), [pnpm](pnpm.md#what-link-adds), [uv](uv.md#what-link-adds),
[kubectl](kubectl.md#what-link-adds) and [Git](git.md#what-link-adds).
