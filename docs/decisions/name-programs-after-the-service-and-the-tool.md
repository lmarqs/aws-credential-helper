---
description: Records why each program name is the AWS service and the tool that calls it.
audience: Whoever wants to add or rename a program
---
# Name programs after the service and the tool

A name is `aws-credential-helper`, the AWS service and the tool that calls it, such as
`aws-credential-helper-ecr-docker`.

## What happened

The first names said what was downloaded, such as `-oci`, `-npm` and `-k8s`. They did not say which tool called which
program: pnpm called `-npm`, and npm called none.

## Options

| Option | For | Against |
| --- | --- | --- |
| What is downloaded: `-npm` | Short | Can name a tool that never calls it |
| The AWS service, and more only when needed: `-ecr`, `-codeartifact-npm` | Short, and matches the settings | Two patterns to remember |
| **The service and the tool**: `-ecr-docker`, `-codeartifact-pnpm` | One pattern, which says who calls it | Longer, but people rarely type it |

## What follows

- Docker and uv [require a name](one-program-with-a-name-for-each-tool.md#what-happened), so the program also has
  `docker-credential-aws-credential-helper` and `keyring`.
- Helm has no name, because it calls the program in Docker's file.
