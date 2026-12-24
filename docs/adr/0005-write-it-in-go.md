---
description: Records why the program is written in Go, after working versions in Bash and Python.
audience: Whoever wants to rewrite it, or add a large library
---
# Write it in Go

The first version was in Bash, because it only had to run two commands for Docker. With five tools, its main script
passed 300 lines and held the code of every tool, and people had to install the AWS CLI, `aws-vault`, `yq` and `jq`
first. A small version in Python then showed, with Docker, that [the AWS SDK
alone](0001-use-the-login-that-the-shell-has.md) was enough.

Tools start the program again for each request, on computers that may have nothing else installed.

- **Bash** is quick to change, and cannot use an AWS SDK.
- **Python** has a complete SDK and needs little code, but each computer needs Python and the libraries too.
- **Go** has an SDK too, and builds one file that needs nothing else.

It is Go. The commands use only the standard library, and there are two libraries besides the AWS SDK: one reads and
writes YAML, and one adds a value to a JSON file without changing the order of its keys.

Because of this:

- A release needs one file for each system and processor.
- The SDK for Go has no call for a CodeCommit password, so the program signs it itself.
