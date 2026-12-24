---
description: Records why the program is written in Go, after working versions in Bash and Python.
audience: Whoever wants to rewrite it, or add a large library
---
# Write it in Go

The program is in Go, with as few libraries as possible.

## What happened

The first version was in Bash, because it only had to run two commands for Docker. With five tools, its main script
passed 300 lines and held the code of every tool, and people had to install the AWS CLI, `aws-vault`, `yq` and `jq`
first. A small version in Python then showed, with Docker, that
[the AWS SDK alone](use-the-login-that-the-shell-has.md) was enough.

Tools start the program again for each request, on computers that may have nothing else installed.

## Options

| Option | For | Against |
| --- | --- | --- |
| Bash | Quick to change | Cannot use an AWS SDK |
| Python | Has an SDK, and needs little code | Each computer needs Python and the libraries too |
| **Go** | Has an SDK, and builds one file that needs nothing else | A release needs one file for each system and processor |

## What follows

- The commands use only the standard library. Besides the AWS SDK there are two libraries: one reads and writes YAML,
  and one adds a value to a JSON file without changing the order of its keys.
- The SDK for Go has no call for a CodeCommit password, so the program signs it itself.
