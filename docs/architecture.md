---
description: Maps the parts of the program, what each one does, and which may depend on which.
audience: Whoever changes the code or adds a tool
---
# Architecture

The program turns an AWS login into the credential that a tool asks for. It is one Go program that runs for a moment
each time a tool calls it. Nothing runs in the background, and it saves no credential.

## Parts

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

An arrow means "depends on".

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

`internal/credential` depends on no other part, and a tool depends on neither `internal/aws` nor another tool. So each
tool can change alone, and the tests need no AWS account. `mise run lint` fails when an import breaks this rule.

## When a tool asks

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

The other tools follow the same steps, with these differences:

- For kubectl and Git, the helper signs the credential itself with the login, and does not ask AWS for one.
- kubectl sends the name of a cluster, not an address.
- pnpm sends nothing, so the helper uses [the only npm entry](features/pnpm.md#limits).

## Add a tool

1. Write `internal/tools/<tool>`, with an answer and a link.
2. Add its [name](decisions/one-program-with-a-name-for-each-tool.md) to `run` in `main.go`, and a link with that name
   to `packaging/bin`.
3. Add it to `tools` and to the usage text in `command.go`.
4. When it uses another AWS service, add an interface to `internal/credential`, its call to `internal/aws`, and a
   section to `internal/settings`.
5. Write its [feature page](features/README.md).
