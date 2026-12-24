---
description: Records why one file says which profile each registry and cluster uses, and why it is YAML.
audience: Whoever wants to move, split or change the format of config.yaml
---
# Keep the profiles in one settings file

One `config.yaml` lists every registry and cluster, each with an optional profile.

## What happened

Docker tells the helper only the address of the registry. The address holds the account and the region, but one person
can have several profiles for the same account, such as one that reads and one that administers. Something has to say
which one to use.

## Options

| Option | For | Against |
| --- | --- | --- |
| The profile in each tool's file | No file of ours | Docker has no place for it, and a change means editing several files in different formats |
| Only the login of the shell | No profile at all | Not enough for a person whose cluster needs another login |
| **One file of ours** | One place to change, which a team can share | One more file |

It is YAML because kubeconfig is YAML too, so one library reads both. TOML would add a second one.

## What follows

- The profile is optional, so a person with one login [can leave it out](../features/login.md#choose-between-the-two).
- The program answers only for what is in the file.
