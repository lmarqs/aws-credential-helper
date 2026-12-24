---
description: Explains which AWS login the helper uses, how to give it one, and what happens without one.
audience: Whoever signs in to AWS to use a tool, or chooses a profile for an entry
keywords: [AWS_PROFILE, aws sso login, aws-vault, mfa_serial, slow, timeout]
---
# Login

The helper uses the AWS login that you already have. It
[never signs in](../decisions/use-the-login-that-the-shell-has.md) for you.

## Which login is used

1. The `profile` of the entry, when it has one. It wins even when the shell has `AWS_*` variables.
2. Without it, the login of the shell. The AWS SDK looks in its usual places, such as the `AWS_*` variables,
   `AWS_PROFILE`, the default profile or the role of the machine.

## Choose between the two

- **Leave `profile` out** when one login is enough. Each person signs in as they prefer, for example:

  ```bash
  aws-vault exec my-profile -- docker pull 123456789012.dkr.ecr.us-east-1.amazonaws.com/example
  ```

- **Set `profile`** when entries need different logins, such as one that only downloads and one for a cluster. The SDK
  has to find that login by itself, for example after `aws sso login --profile my-profile`.

A login that only `aws-vault` holds is not found through `profile`, so leave it out in that case.

## Without a login

The tool fails, and you sign in and run it again.

- It can take about five seconds to fail, because the SDK also looks for the login of an EC2 machine.
- A profile with `mfa_serial` always fails, because the helper never asks for a code. Leave `profile` out, and sign in
  to the shell first.
