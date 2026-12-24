---
description: Records why link never removes or replaces what a person has in a file, and why there is no unlink.
audience: Whoever wants to add an unlink, or make link replace an old line
---
# `link` only adds

`link` edits files that people wrote themselves, such as `~/.docker/config.json`, `~/.kube/config` and `~/.gitconfig`.
An early version had an `unlink`, and its `link` deleted its own old pnpm lines. A review found that `unlink` could
lose a Docker, uv or Git helper that the person had before. To remove safely, a program has to know who wrote each
line, and what was there before.

- **Remembering what it added**, in a file of its own, makes `unlink` and changes easy to use. But the record becomes
  wrong as soon as someone edits a file by hand or copies it to another computer, and then the program deletes something
  that is not its own.
- **Recognizing its lines by their contents** needs no record. But the default registry of pnpm looks the same whether
  this program or a person wrote it.
- **Only adding** cannot lose anything. The person deletes old lines by hand.

`link` only adds. When a file has another value in the same place, it stops, names it and changes nothing in that file.

Because of this:

- After a registry or a cluster changes in the settings, `link` can ask the person to delete the old lines first.
- To undo a link takes an editor, so the page of each tool shows its lines.
