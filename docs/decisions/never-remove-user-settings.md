---
description: Records why link never removes or replaces what a person has in a file, and why there is no unlink.
audience: Whoever wants to add an unlink, or make link replace an old line
---
# Never remove user settings

The program never removes or replaces what a person has in a tool's file. `link` only adds, and there is no `unlink`.
When a file has another value in the same place, `link` stops, names it and changes nothing in that file.

## What happened

`link` edits files that people wrote themselves, such as `~/.docker/config.json`, `~/.kube/config` and `~/.gitconfig`.
An early version had an `unlink`, and its `link` deleted its own old pnpm lines. A review found that `unlink` could lose
a Docker, uv or Git helper that the person had before.

To remove safely, a program has to know who wrote each line, and what was there before.

## Options

| Option | For | Against |
| --- | --- | --- |
| Remember what it added, in a file of its own | Makes `unlink` and changes easy to use | The record is wrong as soon as someone edits a file by hand or copies it to another computer, and then the program deletes something that is not its own |
| Recognize its lines by their contents | Needs no record | Some lines look the same whoever wrote them, such as the default registry of pnpm |
| **Only add** | Cannot lose anything | The person deletes old lines by hand |

## What follows

- After a registry or a cluster changes in the settings, `link` can ask the person to delete the old lines first.
- To undo a link takes an editor, so [the page of each tool shows its lines](../features/link.md#undo-it).
