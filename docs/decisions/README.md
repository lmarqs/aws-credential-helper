---
description: Lists the decision records, and says what earns one and how it is written.
audience: Whoever looks for a decision or wants to change one
---
# Decisions

## Records

| Decision | It answers |
| --- | --- |
| [Use the login that the shell has](use-the-login-that-the-shell-has.md) | Why does it never sign in, or run `aws-vault` or the AWS CLI? |
| [Never remove user settings](never-remove-user-settings.md) | Why is there no `unlink`, and why does `link` stop instead of replacing a line? |
| [One program with a name for each tool](one-program-with-a-name-for-each-tool.md) | Why not one command, or a program for each tool? Why is npm left out? |
| [Name programs after the service and the tool](name-programs-after-the-service-and-the-tool.md) | Why `aws-credential-helper-ecr-docker`? |
| [Keep the profiles in one settings file](keep-the-profiles-in-one-settings-file.md) | Why is there a `config.yaml`, and why is it YAML? |
| [Name the settings sections after AWS services](name-the-settings-sections-after-aws-services.md) | Why `ecr` and `eks`, and not `docker` and `kubectl`? |
| [Write it in Go](write-it-in-go.md) | Why Go, after versions in Bash and Python? |

## Add or change one

A decision earns a record when all of these are true:

- It is hard to undo.
- It would surprise someone who reads the code.
- It was chosen over a real alternative.

Each record holds one decision. Its title is the decision, and the file has the same name. When the decision changes,
edit the record. When it no longer holds, delete it; Git keeps the old text.
