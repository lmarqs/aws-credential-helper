---
description: Maps the parts of the program, what each one does, and which may depend on which.
audience: Whoever changes the code
---
# Architecture

The program turns an AWS login into the credential that a tool asks for. It is one Go program that runs for a moment
each time a tool calls it. Nothing runs in the background, and it saves no credential.

## Parts

| Part | What it does |
| --- | --- |
| `cmd/aws-credential-helper` | Reads the name it was called with, connects the other parts, and runs `link` and `status` |
| `internal/credential` | Holds the rules: which entry an address belongs to, and the interfaces for what is needed from AWS |
| `internal/tools/<tool>` | Speaks to one tool: `answer.go` replies to its requests, and `link.go` changes its file |
| `internal/aws` | Gets each credential with the AWS SDK. It is the only part that knows the SDK |
| `internal/settings` | Reads `config.yaml` and refuses mistakes |
| `internal/files` | Changes a person's file in one step, with a backup |
| `internal/fakeaws` | Stands in for AWS in the tests |
| `packaging/bin` | The links that give the program its [other names](decisions/one-program-with-a-name-for-each-tool.md) |

## Which part may depend on which

`internal/credential` depends on no other part, and a tool depends on neither `internal/aws` nor another tool. So each
tool can change alone, and the tests need no AWS account. `mise run lint` fails when an import breaks this rule.

An arrow means "depends on":

```mermaid
flowchart LR
  run["cmd/aws-credential-helper"] --> tools["internal/tools/*"]
  run --> settings["internal/settings"]
  run --> aws["internal/aws"]
  run --> credential["internal/credential"]
  tools --> credential
  tools --> files["internal/files"]
  settings --> credential
  aws --> credential
```

## What happens when a tool asks

The helper finds the entry for the request, and the AWS SDK finds the login. With Docker:

```mermaid
sequenceDiagram
  participant Docker
  participant Helper as aws-credential-helper
  participant SDK as AWS SDK
  participant AWS
  Docker->>Helper: get, with the registry's address
  Helper->>Helper: find the entry in config.yaml
  Helper->>SDK: the entry's region, and its profile if any
  SDK->>SDK: find the login
  SDK->>AWS: ask for a credential
  AWS-->>SDK: credential
  SDK-->>Helper: credential
  Helper-->>Docker: credential
```

The other tools differ in what they send and in who makes the credential:

| Tool | What it sends | Who makes the credential |
| --- | --- | --- |
| Docker, uv | An address | AWS |
| pnpm | Nothing, so the helper uses [the only npm entry](features/pnpm.md#limits) | AWS |
| kubectl | The name of a cluster | The helper, which signs it with the login |
| Git | An address and a repository | The helper, which signs it with the login |
