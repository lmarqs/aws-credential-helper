---
description: Records why the program never signs in, and leaves finding the login to the AWS SDK.
audience: Whoever wants to add a sign-in, or a call to aws-vault or the AWS CLI
---
# Use the login that the shell has

The program never signs in. It uses the AWS SDK, which finds the login that the person already has.

## What happened

A team was tired of putting `aws-vault exec <profile> --` before every command, only to download Docker images and
packages. The first version that worked was a shell script that ran `aws-vault` and the AWS CLI for each credential.

It worked only for people who used `aws-vault`. It could open a browser in the middle of a `docker pull`, and when
several tools asked at once, it needed a lock so that only one would.

But a person can already be signed in to AWS in many ways: `aws sso login`, `aws-vault exec`, `AWS_*` variables, or the
role of a machine. When the shell is signed in, no matter how, the tools should work.

## Options

| Option | For | Against |
| --- | --- | --- |
| Its own sign-in | Can last 30 days, and ask only for the right to download | Needs a service to run and people to manage in it, and keeps one more secret |
| Run `aws-vault` and the AWS CLI | Gives the sign-in for free | Works only for people who use them, and makes two more programs to install |
| **Use the AWS SDK** | Finds every login that AWS supports, with nothing else to install | The person has to sign in first |

## What follows

- When nobody is signed in, [the tool fails](../features/login.md#without-a-login).
- A credential can do whatever its login can do. To limit it to downloads, use a profile with a role that can only read.
- The program stores nothing. Permanent AWS keys belong in `aws-vault`, and other passwords in a password manager.
