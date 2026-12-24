---
description: Explains how pnpm gets a token for CodeArtifact, and how scopes choose which packages use it.
audience: Whoever installs npm packages from CodeArtifact
keywords: [npmrc, _authToken, auth.ini, 401]
---
# pnpm

pnpm 12 asks the helper for a token when it needs a package from CodeArtifact. No token is saved in a file.

## Set it up

1. Add the `/npm/` address to `codeartifact` in the [settings](settings.md).
2. Run `aws-credential-helper link pnpm`.

## Choose the packages

| `scopes` in the entry | What comes from CodeArtifact |
| --- | --- |
| Left out | Every package. For the public ones, the CodeArtifact repository needs a connection to public npm |
| `["@example"]` | Only packages whose name starts with `@example/` |

A scope is the smallest choice, because pnpm cannot send a single package to a registry.

## What `link` adds

The registry, and the program to ask for its token:

```ini
registry=https://example-123456789012.d.codeartifact.us-east-1.amazonaws.com/npm/private/
//example-123456789012.d.codeartifact.us-east-1.amazonaws.com/npm/private/:tokenHelper=/…/aws-credential-helper-codeartifact-pnpm
```

With scopes, a line such as `@example:registry=…` for each one takes the place of the first.

The file is `auth.ini`, in the first of these folders:

1. The one in `PNPM_CONFIG_HOME`
2. `pnpm` in the one in `XDG_CONFIG_HOME`
3. `~/Library/Preferences/pnpm` on a Mac, and `~/.config/pnpm` on Linux

It is not `~/.npmrc`, because npm reads that file too, and would go to CodeArtifact without a token.

## Change the registry

1. Change the address in the settings.
2. Delete the lines of the old registry from `auth.ini`.
3. Run `aws-credential-helper link pnpm`.

Until then, the helper refuses to answer, because pnpm would send the new token to the old registry.

## Limits

- **Only one `/npm/` entry.** pnpm does not say which registry it needs a token for, so the helper could not choose.
- **No `_authToken` for the same registry** in `auth.ini`. `link` stops until you delete that line.
