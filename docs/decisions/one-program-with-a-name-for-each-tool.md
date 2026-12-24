---
description: Records why one program answers every tool under different names, and why npm is not supported.
audience: Whoever wants to add a tool, or use a helper that already exists
---
# One program with a name for each tool

There is one program. It looks at the name it was called with to know which tool is asking, and its other names are
links to it.

## What happened

Each tool finds its helper in its own way, so one command such as `aws-credential-helper get` cannot answer them all:

| Tool | What it can run |
| --- | --- |
| Docker | Only a program whose name starts with `docker-credential-` |
| uv | Only a program called `keyring` |
| pnpm | One path, with no arguments. It does not say which registry it needs |
| kubectl, Git | Any command |

## Options

| Option | For | Against |
| --- | --- | --- |
| Use a helper that already exists for each tool | Less code here | People install and set up several programs, and Amazon's for Docker cannot use a different profile for each registry |
| A separate program for each tool | Simple | Each one holds its own copy of the AWS SDK |
| **One program with several names** | One file to install | The names have to come with it, as links |

## What follows

- A release brings the links.
- One of them is `keyring`, which can hide one the person already has. So it has to
  [pass on](../features/uv.md#when-you-already-use-keyring) what is not its own.
- A tool that cannot run a program cannot be supported. npm is one: it only reads a token from its settings, so
  something would have to run before each `npm` command, which is what this program exists to avoid.
