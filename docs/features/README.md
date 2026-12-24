---
description: Lists what the program does, and which page describes each command and tool.
audience: Whoever uses the program or changes what it does
---
# Features

| Page | What it describes |
| --- | --- |
| [Settings](settings.md) | `config.yaml`: its place, its sections, the login each entry uses, and what counts as a mistake |
| [`link` and `status`](link-and-status.md) | Connecting tools, what is never changed, and how to undo it |
| [Docker and Helm](docker.md) | Images and charts in ECR |
| [pnpm](pnpm.md) | npm packages in CodeArtifact, all of them or only some scopes |
| [uv](uv.md) | Python packages in CodeArtifact, and the `keyring` program |
| [kubectl](kubectl.md) | EKS clusters |
| [Git](git.md) | CodeCommit repositories |

npm is not supported, because it [cannot call a helper](../decisions/one-program-with-a-name-for-each-tool.md). pip is
left out because uv is enough for Python.
