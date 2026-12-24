---
description: Records why the program never signs in, and leaves finding the login to the AWS SDK.
audience: Whoever wants to add a sign-in, or a call to aws-vault or the AWS CLI
---
# Use the login that the shell has

A team was tired of putting `aws-vault exec <profile> --` before every command, only to download Docker images and
packages. The first design was a program with its own sign-in, good for 30 days. The first version that worked was a
shell script that ran `aws-vault` and the AWS CLI for each credential.

That script worked only for people who used `aws-vault`. It could open a browser in the middle of a `docker pull`, and
when several tools asked at once, it needed a lock so that only one would.

A person can already be signed in to AWS in many ways: `aws sso login`, `aws-vault exec`, `AWS_*` variables, or the role
of a machine. When the shell is signed in, no matter how, the tools should work.

- **Its own sign-in** could last longer and ask only for the right to download. It would need a service to run and
  people to manage in it, and it would be one more place that keeps a secret.
- **Running `aws-vault` and the AWS CLI** gives the sign-in for free, but only to the people who use them, and it makes
  two more programs to install.
- **The AWS SDK** finds every login that AWS supports, in the order that AWS documents, with nothing else to install.

The program uses the AWS SDK and never signs in. It passes on a `profile` when the settings have one, and the SDK does
the rest.

Because of this:

- When nobody is signed in, the tool fails, and the person signs in and runs it again.
- The login of `aws-vault` is separate from that of `aws sso login`. A `profile` in the settings does not find a login
  that only `aws-vault` holds. Leave `profile` out, and run the tool inside `aws-vault exec`.
- A credential can do whatever its login can do. To limit it to downloads, use a profile with a role that can only read.
- The program stores nothing. Permanent AWS keys belong in `aws-vault`, and other passwords in a password manager.
