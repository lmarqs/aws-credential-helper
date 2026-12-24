---
description: Lists the decision records, and says what earns one.
audience: Whoever looks for a decision or wants to change one
---
# Decisions

| Decision | It answers |
| --- | --- |
| [Use the login that the shell has](use-the-login-that-the-shell-has.md) | Why does it never sign in, or run `aws-vault` or the AWS CLI? |
| [`link` only adds](link-only-adds.md) | Why is there no `unlink`, and why does `link` stop instead of replacing a line? |
| [One program with a name for each tool](one-program-with-a-name-for-each-tool.md) | Why does one program have eight names, and why is npm left out? |
| [One settings file, with a section for each AWS service](one-settings-file-with-a-section-for-each-aws-service.md) | Why is there a settings file, and why are its sections AWS services? |
| [Write it in Go](write-it-in-go.md) | Why is it in Go, after versions in Bash and Python? |

A decision earns a record when it is hard to undo, would surprise someone who reads the code, and was chosen over a real
alternative. The title is the decision, and the file has the same name.

When a decision changes, edit its record. When it no longer holds, delete the record; Git keeps the old text.
