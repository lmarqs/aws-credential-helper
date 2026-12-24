---
description: Records why one program answers every tool under different names, and why npm is not supported.
audience: Whoever wants to add a tool, rename a program or use a helper that already exists
---
# One program with a name for each tool

Each tool finds its helper in its own way, and some leave no choice. Docker runs only a program whose name starts with
`docker-credential-`. uv runs only a program called `keyring`. pnpm runs one path, with no arguments, and does not say
which registry it needs. So one command such as `aws-credential-helper get` cannot answer them all.

- **A helper that already exists for each tool**, such as Amazon's for Docker or the AWS CLI for Git and kubectl, is
  less code here. But people would install and set up more programs, and Amazon's for Docker cannot use a different
  profile for each registry.
- **A separate program for each tool** is simple, but each one holds its own copy of the AWS SDK.
- **One program that looks at the name it was called with** is one file. The other names are links to it.

There is one program, and a release brings the links.

The names changed too. The first ones said what was downloaded, such as `-oci`, `-npm` and `-k8s`, and did not say which
tool called which. Now a name is the AWS service and the tool that calls it, such as `aws-credential-helper-ecr-docker`,
beside the two names that Docker and uv require. Helm has no name, because it calls the one in Docker's file.

Because of this:

- A tool that cannot run a program cannot be supported. npm is one: it only reads a token from its settings, so
  something would have to run before each `npm` command, which is what this program exists to avoid.
- A release brings a `keyring` that can hide one the person already has, so it has to
  [pass on](../features/uv.md#when-you-already-use-keyring) what is not its own.
