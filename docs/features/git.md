---
description: Explains how Git gets a password for CodeCommit, and what happens with other sites.
audience: Whoever clones or pushes to CodeCommit over HTTPS
keywords: [credential.helper, osxkeychain, 403]
---
# Git

Git asks the helper for a password for each CodeCommit address in the settings. GitHub and other sites keep the login
they have.

`link git` adds these lines to your global Git settings, or to the file in `GIT_CONFIG_GLOBAL`:

```ini
[credential "https://git-codecommit.us-east-1.amazonaws.com"]
	helper =
	helper = !aws-credential-helper-codecommit-git
	UseHttpPath = true
```

- The empty `helper` turns off, for this address, the helpers that you set for every site. The Mac's Keychain would
  otherwise save a password that soon expires.
- `UseHttpPath` makes Git say which repository it needs, because the password is signed for one repository.
- One entry covers every repository of a region. Whether you can clone or push depends on the login.
- It stops when you already have other credential settings for that address, such as those for the AWS CLI.
- A request without encryption, `http://`, gets no password.
