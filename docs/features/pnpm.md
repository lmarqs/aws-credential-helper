---
description: Explains how pnpm gets a token for CodeArtifact, and how scopes choose which packages use it.
audience: Whoever installs npm packages from CodeArtifact
keywords: [npmrc, _authToken, 401]
---
# pnpm

pnpm 12 asks the helper for a token when it needs a package from CodeArtifact. No token is saved in a file.

## Which packages

| `scopes` in the entry | What comes from CodeArtifact |
| --- | --- |
| Left out | Every package. For the public ones, the CodeArtifact repository needs a connection to public npm |
| `["@example"]` | Only packages whose name starts with `@example/` |

A scope is the smallest choice, because pnpm ignores such a line for a single package.

## What `link pnpm` adds

It adds these lines to `auth.ini`. With scopes, a line such as `@example:registry=…` for each one takes the place of the
first:

```ini
registry=https://example-123456789012.d.codeartifact.us-east-1.amazonaws.com/npm/private/
//example-123456789012.d.codeartifact.us-east-1.amazonaws.com/npm/private/:tokenHelper=/…/aws-credential-helper-codeartifact-pnpm
```

`auth.ini` is in the first of these folders:

1. The one in `PNPM_CONFIG_HOME`
2. `pnpm` in the one in `XDG_CONFIG_HOME`
3. `~/Library/Preferences/pnpm` on a Mac, and `~/.config/pnpm` on Linux

The lines are not in `~/.npmrc`, because npm reads that file too, and would go to CodeArtifact without a token.

When mise installed the program, the path in `tokenHelper` goes through mise's `latest` folder, so it still works
after an upgrade.

## Limits

- **One `/npm/` entry.** pnpm does not say which registry it needs a token for, so the helper could not choose.
- **Changing the registry takes two steps.** `link` asks you to delete the lines of the old one first. Until then, the
  helper refuses to answer, because pnpm would send the new token to the old registry.
- **An `_authToken` for the same registry in `auth.ini` stops `link`.** Delete that line first.
