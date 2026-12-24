---
description: Records why the sections of config.yaml are AWS services, and why a cluster has no short name.
audience: Whoever wants to add or rename a section or a key in config.yaml
---
# Name the settings sections after AWS services

The sections are `ecr`, `codeartifact`, `codecommit` and `eks`.

## What happened

The sections were first named after what they hold: `oci`, `npm`, `py`, `git` and `k8s`. Those names suggest that any
registry or cluster works, while every one of them has to be in AWS.

## Options

| Option | For | Against |
| --- | --- | --- |
| What they hold: `oci`, `k8s` | One section for each kind of address | Suggests that it works outside AWS |
| **The AWS service**: `ecr`, `eks` | Says exactly what works | npm and Python share one section |

## What follows

- In `codeartifact`, the address says whether an entry is for npm or for Python.
- A person names a tool in `link docker`, but a service in the file. The
  [settings page](../features/settings.md#sections) shows which goes with which.
- An `eks` entry uses the name that the cluster has in AWS. It once had a second `name`, which only repeated it. Without
  it, two clusters with the same name cannot be in one file.
