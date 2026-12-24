---
description: Explains how uv gets a token for CodeArtifact through a program called keyring.
audience: Whoever installs Python packages from CodeArtifact, or already uses keyring
keywords: [pip, UV_INDEX, 401]
---
# uv

uv can ask only a program called `keyring` for a password, so this program also answers to that name.

`link uv` adds `keyring-provider = "subprocess"` to `uv/uv.toml`, in `XDG_CONFIG_HOME` or in `~/.config`. It also
makes a link called `keyring` beside `aws-credential-helper`, when it is not there.

## In your project

Which packages come from CodeArtifact is a choice of each project, in its `pyproject.toml`. The address of the index
needs a user name, or uv does not ask for a password:

```toml
[[tool.uv.index]]
name = "private"
url = "https://aws@example-123456789012.d.codeartifact.us-east-1.amazonaws.com/pypi/private/simple/"
```

The address in the settings can end at the repository's name, without `simple/`, because the helper compares only the
host.

## When you already use `keyring`

Ours can hide it. It answers only for the addresses in the settings, and passes every other request to the next
`keyring` in your `PATH`.

When the other one comes first in your `PATH`, uv never finds ours, and `status` says `unlinked`. Put the folder of
`aws-credential-helper` first.
