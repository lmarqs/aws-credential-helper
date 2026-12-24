---
description: Explains how Git gets a password for CodeCommit, and what happens with other sites.
audience: Whoever clones or pushes to CodeCommit over HTTPS
keywords: [credential.helper, osxkeychain, 403]
---
# Git

Git asks the helper for a password for each CodeCommit address in the settings. Whether you can clone or push depends on
the [login](login.md).

## Set it up

1. Add the address of the region to `codecommit` in the [settings](settings.md). It covers every repository there.
2. Run `aws-credential-helper link git`.

## What `link` adds

```ini
[credential "https://git-codecommit.us-east-1.amazonaws.com"]
	helper =
	helper = !aws-credential-helper-codecommit-git
	UseHttpPath = true
```

| Line | Why it is there |
| --- | --- |
| Empty `helper` | Turns off, for this address, the helpers that you set for every site. The Mac's Keychain would save a password that soon expires |
| `helper` | Makes Git call this program |
| `UseHttpPath` | Makes Git say which repository it needs, because the password is signed for one repository |

The file is your global Git settings, or the one in `GIT_CONFIG_GLOBAL`.

## Other sites

GitHub and the others keep the login they have.

## Limits

- **`link` stops** when you already have other credential settings for that address, such as those for the AWS CLI.
- **`http://` gets no password**, because it would travel without encryption.
