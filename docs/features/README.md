---
description: Lists what the program does, and which page describes each command, setting and tool.
audience: Whoever uses the program or changes what it does
---
# Features

## Setting up

| Page | It answers |
| --- | --- |
| [Settings](settings.md) | What goes in `config.yaml`, and where is it? |
| [Login](login.md) | Which AWS login is used, and what happens without one? |
| [`link`](link.md) | How do I connect a tool, and what changes in my files? |
| [`status`](status.md) | Which tools are connected? |

## Tools

| Page | What it covers |
| --- | --- |
| [Docker and Helm](docker.md) | Images and charts in ECR |
| [pnpm](pnpm.md) | npm packages in CodeArtifact |
| [uv](uv.md) | Python packages in CodeArtifact |
| [kubectl](kubectl.md) | EKS clusters |
| [Git](git.md) | CodeCommit repositories |

## Not supported

- **npm**, because it [cannot call a helper](../decisions/one-program-with-a-name-for-each-tool.md).
- **pip**, because uv is enough for Python.
