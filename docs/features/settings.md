---
description: Explains config.yaml, where it is, which AWS login each entry uses, and what counts as a mistake.
audience: Whoever writes or shares a config.yaml
keywords: [AWS_PROFILE, mfa_serial, XDG_CONFIG_HOME, slow, timeout]
---
# Settings

`config.yaml` lists the registries and clusters to answer for. The README has [an example of each
section](../../README.md#set-it-up). A team can share one file, because it holds no secret.

## Sections

| Section | An entry has | Optional | Used by |
| --- | --- | --- | --- |
| `ecr` | `registry` | `profile` | [Docker and Helm](docker.md) |
| `codeartifact` | `registry`, with `/npm/` or `/pypi/` in its address | `profile`, and `scopes` for `/npm/` | [pnpm](pnpm.md) and [uv](uv.md) |
| `eks` | `cluster` and `region` | `profile` | [kubectl](kubectl.md) |
| `codecommit` | `registry` | `profile` | [Git](git.md) |

The region and the account come from the address of the registry. An address that is not in the settings belongs to
someone else, so the helper gives no credential for it.

## Which login is used

1. The entry's `profile`, when it has one. It wins even when the shell has `AWS_*` variables.
2. Without it, the login of the shell. The AWS SDK finds it in its usual places, such as the `AWS_*` variables,
   `AWS_PROFILE`, the default profile or the role of the machine.

So a team can leave `profile` out, and each person signs in as they prefer:

```bash
aws-vault exec my-profile -- docker pull 123456789012.dkr.ecr.us-east-1.amazonaws.com/example
```

A `profile` is useful when entries need different logins, such as one that only downloads and one for a cluster.

The program [never signs in](../decisions/use-the-login-that-the-shell-has.md):

- It never asks for a code, so a profile with `mfa_serial` does not work.
- Without a login, a tool can wait about five seconds before it fails, because the SDK also looks for the login of an
  EC2 machine.

## Where the file is

The first of these that is set:

1. The file in `AWS_CREDENTIAL_HELPER_CONFIG`
2. `aws-credential-helper/config.yaml` in the folder in `XDG_CONFIG_HOME`
3. `~/.config/aws-credential-helper/config.yaml`, also on a Mac

A program opened outside the terminal may not have these variables, so the last one is the safest.

## Mistakes

With a mistake in the file, no tool gets a credential, because guessing could use the wrong login:

- A key that does not exist, such as `profil`
- An address of the wrong kind, or a CodeArtifact address without `https://`
- One host with two profiles, since a tool can ask with only the host. An `/npm/` and a `/pypi/` address can differ
- Two clusters with the same name, even in different regions
- A scope without `@`
- More than one YAML document
