---
description: Lists the decision records, and says what earns one.
audience: Whoever looks for a decision or wants to change one
---
# Decisions

| Decision | It answers |
| --- | --- |
| [0001](0001-use-the-login-that-the-shell-has.md) | Why does it never sign in, or run `aws-vault` or the AWS CLI? |
| [0002](0002-link-only-adds.md) | Why is there no `unlink`, and why does `link` stop instead of replacing a line? |
| [0003](0003-one-program-with-a-name-for-each-tool.md) | Why does one program have eight names, and why is npm left out? |
| [0004](0004-one-settings-file-by-aws-service.md) | Why is there a settings file, and why are its sections AWS services? |
| [0005](0005-write-it-in-go.md) | Why is it in Go, after versions in Bash and Python? |

A decision earns a record when it is hard to undo, would surprise someone who reads the code, and was chosen over a real
alternative. The file is `NNNN-<slug>.md`, and its number is never used again.

When a decision changes, edit its record. When it no longer holds, delete the record; Git keeps the old text.
