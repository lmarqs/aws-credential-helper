---
description: Explains how to build and test the program, add a tool and make a release.
audience: Whoever changes the code
---
# Development

[mise](https://mise.jdx.dev) installs Go, the linters and [the-cook](https://github.com/lmarqs/the-cook), and runs every
task. You need no AWS account.

## Build and test

```bash
mise install
mise run lint
mise run test
mise run build    # writes to dist/
```

Each branch has its own folder, as [the page about worktrees](../.worktrees/README.md) explains.

A reviewer also checks the [coding standards](standards.md), which no tool can.

## Add a tool

1. Write `internal/tools/<tool>`, with an answer and a link.
2. When it uses another AWS service, add an interface to `internal/credential`, its call to `internal/aws`, and a
   section to `internal/settings`.
3. Choose its [name](decisions/name-programs-after-the-service-and-the-tool.md). Add it to `run` in `main.go`, and add a
   link with that name to `packaging/bin`.
4. Add the tool to `tools` and to the usage text in `command.go`.
5. Write its [feature page](features/README.md).

## Make a release

Merge to `main`. The commits since the last release decide what happens:

| Commit | New version |
| --- | --- |
| `fix:` | Patch, such as 1.0.1 |
| `feat:` | Minor, such as 1.1.0 |
| Breaking change | Major, such as 2.0.0 |
| Only others, such as `docs:` or `refactor:` | No release |
