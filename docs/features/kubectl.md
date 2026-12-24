---
description: Explains how kubectl signs in to EKS clusters, and why it is linked only by name.
audience: Whoever uses kubectl with EKS
keywords: [kubeconfig, update-kubeconfig, Unauthorized]
---
# kubectl

kubectl asks the helper for a token for the cluster it is about to use. Each cluster has its own region and profile, so
you can use clusters in several accounts without changing the login.

## Set it up

1. Add each cluster to `eks` in the [settings](settings.md).
2. Run `aws-credential-helper link kubectl`. It asks AWS for the address of each new cluster, so sign in first, also for
   `--dry-run`.
3. Choose the cluster by its name:

   ```bash
   kubectl --context example-dev get pods
   ```

## What `link` adds

For each cluster:

- A context and a user, with the cluster's name
- The cluster, with its ARN as its name

The file is `~/.kube/config`, or the first one in `KUBECONFIG`. Its comments and order stay, but its indentation can
change.

## Why a plain `link` leaves it out

An early version linked kubectl with the rest. On a computer with no current cluster, it also made the last one in the
list the current one, even one that the person could change. Now you ask for kubectl by name, and `link` never changes
the current context.

## Change the region of a cluster

1. Change it in the settings. `status` now says `unlinked`, because the lines still lead to the old cluster.
2. Delete the context and the user with that name from the file.
3. Run `aws-credential-helper link kubectl`.

## Limits

- **`link` stops** when another context or user has the cluster's name.
- **What you can do in a cluster** depends on the profile and on the cluster, not on this program.
