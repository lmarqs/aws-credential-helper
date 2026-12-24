---
description: Explains how uv gets a token for CodeArtifact through a program called keyring.
audience: Whoever installs Python packages from CodeArtifact, or already uses keyring
keywords: [pip, keyring-provider, 401]
---
# uv

uv asks the helper for a token when it needs a package from CodeArtifact. It can ask only a program called `keyring`, so
the helper also answers to that name.

## Set it up

1. Add the `/pypi/` address to `codeartifact` in the [settings](settings.md). It can end at the repository's name.
2. Run `aws-credential-helper link uv`.
3. In each project, add the index to `pyproject.toml`, with a user name in its address:

   ```toml
   [[tool.uv.index]]
   name = "private"
   url = "https://aws@example-123456789012.d.codeartifact.us-east-1.amazonaws.com/pypi/private/simple/"
   ```

Without the user name, uv does not ask for a token.

## Choose the packages

Each project chooses in its `pyproject.toml`, so the settings have no `scopes` for uv.

## What `link` adds

- In `uv.toml`: `keyring-provider = "subprocess"`. The file is in `~/.config/uv`, or in `uv` in the folder in
  `XDG_CONFIG_HOME`.
- Beside `aws-credential-helper`: a link called `keyring`, when it is not there. A release already brings it.

## When you already use `keyring`

Ours answers only for the addresses in the settings, and passes every other request to the next `keyring` in your
`PATH`.

When the other one comes first in your `PATH`, uv never finds ours, and `status` says `unlinked`. Put the folder of
`aws-credential-helper` first.
