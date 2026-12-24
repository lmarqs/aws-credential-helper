---
description: Explains the sections of config.yaml, where the file is, and what counts as a mistake.
audience: Whoever writes or shares a config.yaml
keywords: [XDG_CONFIG_HOME, AWS_CREDENTIAL_HELPER_CONFIG]
---
# Settings

`config.yaml` lists the registries and clusters to answer for. An address that is not there belongs to someone else, so
the helper gives no credential for it. A team can share one file, because it holds no secret.

## Sections

The README has [an example of each section](../../README.md#set-it-up).

| Section | An entry has | Optional | Used by |
| --- | --- | --- | --- |
| `ecr` | `registry` | `profile` | [Docker and Helm](docker.md) |
| `codeartifact` | `registry`, with `/npm/` in its address | `profile`, [`scopes`](pnpm.md#choose-the-packages) | [pnpm](pnpm.md) |
| `codeartifact` | `registry`, with `/pypi/` in its address | `profile` | [uv](uv.md) |
| `eks` | `cluster` and `region` | `profile` | [kubectl](kubectl.md) |
| `codecommit` | `registry` | `profile` | [Git](git.md) |

- `profile` chooses [the login](login.md).
- `region` is only for clusters, because the address of a registry already holds it.

## Where the file is

The first of these that is set:

1. The file in `AWS_CREDENTIAL_HELPER_CONFIG`
2. `aws-credential-helper/config.yaml` in the folder in `XDG_CONFIG_HOME`
3. `~/.config/aws-credential-helper/config.yaml`, also on a Mac

The last one is the safest, because a program opened outside the terminal may not have these variables.

## Mistakes

With a mistake in the file, no tool gets a credential, because guessing could use the wrong login.

| Mistake | Why it is one |
| --- | --- |
| A key that does not exist, such as `profil` | The entry would use another login without a word |
| An address of the wrong kind | It cannot work in that section |
| A CodeArtifact address without `https://` | A token is never sent without encryption |
| One host with two profiles in the same kind of entry | A tool can ask with only the host |
| Two clusters with the same name, even in different regions | kubectl asks with only the name |
| A scope without `@` | pnpm would ignore it |
| More than one YAML document | Only the first would be read |
