---
description: Sets the rules for the code that no tool checks, with the reason for each one.
audience: Whoever writes or reviews a change to the code
---
# Coding standards

These are the rules that a person has to check in a review. `mise run lint` checks the rest: the format, common Go
mistakes and [which part may depend on which](architecture.md#which-part-may-depend-on-which).

## Handle passwords and files

- **Never print a secret or the contents of a person's file**, even in an error. Those files can hold passwords. Keep a
  secret in the `Secret` type, which prints `***`, and turn it into text only in the answer to the tool. Leave out the
  error of a parser that can quote the file, and say only which file is wrong.
- **Change a person's file only through `internal/files`.** It makes the backup and replaces the file in one step. Git's
  settings are the exception, because `git config` changes them.

## Handle mistakes

- **Stop instead of guessing.** A guess can use the wrong login, or send a token to the wrong registry. This is why a
  [misspelled key](features/settings.md#mistakes) is an error, and not something to ignore.
- **Name the file or the address in an error, and the fix when there is one.** People see it in the middle of a
  `docker pull`, with nothing else to explain it:

  ```
  aws-credential-helper: pnpm is linked to another registry, run: aws-credential-helper link pnpm
  ```

## Write tests

- **Test what the person sees.** Run the program under its real names against `internal/fakeaws`, and check its output
  and the files it changed. Test a part alone only for cases that are hard to reach this way.
- **Fix a bug with a test that fails without the fix.** Run it on the old code first, to see it fail.

## Keep it small

- **Comment only a reason that the code cannot show.** For anything else, choose a better name.
- **Prefer the standard library.** Each new library is one more thing to trust with a password.
  [The decision to use Go](decisions/write-it-in-go.md#what-follows) names the ones we have.
