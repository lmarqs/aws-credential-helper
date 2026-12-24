---
description: Records why one file says which profile each registry uses, and why its sections are AWS services.
audience: Whoever wants to change the layout of config.yaml
---
# One settings file, with a section for each AWS service

Docker tells the helper only the address of the registry. The address holds the account and the region, but one person
can have several profiles for the same account, such as one that reads and one that administers. Something has to say
which one to use, and each tool keeps its settings in a different format and place.

- **The profile in each tool's file** needs no file of ours. But Docker has no place for it, and changing a profile
  would mean editing several files.
- **Only the login of the shell** needs no profile at all. It is enough for one login, but not for a person whose
  cluster needs another one.
- **One file of ours** holds every registry and cluster, each with an optional profile, and a team can share it.

There is one `config.yaml`. The sections were first named after what they hold: `oci`, `npm`, `py`, `git` and `k8s`.
Those names suggest that any registry or cluster works, while every one of them has to be in AWS. They are now the AWS
services: `ecr`, `codeartifact`, `codecommit` and `eks`.

It is YAML because kubeconfig is YAML too, so one library reads both. TOML would add a second one.

Because of this:

- npm and Python registries share the `codeartifact` section, and the address says which is which.
- A person names a tool in `link docker`, but a service in the file. The [settings
  page](../features/settings.md#sections) shows which goes with which.
- A cluster has no short name of its own. Its entry had a `name` that only repeated the cluster's, so it was removed,
  and two clusters with the same name cannot be in one file.
