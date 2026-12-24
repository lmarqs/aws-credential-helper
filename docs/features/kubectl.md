---
description: Explains how kubectl signs in to EKS clusters, and why it is linked only by name.
audience: Whoever uses kubectl with EKS
keywords: [kubeconfig, update-kubeconfig, Unauthorized]
---
# kubectl

kubectl asks the helper for a token for the cluster it is about to use. Each entry has its own region and profile, so a
person can use clusters in several accounts without changing the login.

```bash
aws-credential-helper link kubectl
kubectl --context example-dev get pods
```

## It is linked only by name

A plain `link` leaves kubectl out. An early version linked it with the rest, and on a computer with no current
cluster, it also made the last cluster in the list the current one, even one that the person could change. Now you ask
for kubectl by name, and `link` never changes the current context.

## What `link kubectl` adds

For each cluster, it adds a context and a user with the cluster's name, and the cluster with its ARN as its name. They
go to `~/.kube/config`, or to the first file in `KUBECONFIG`.

- It asks AWS for the address of a new cluster, so it needs a login that can describe it, also with `--dry-run`.
- It keeps the comments and the order of the file, but can change its indentation.
- It stops when another context or user has that name.
- After you change a cluster's region in the settings, `status` says `unlinked`, because the lines still lead to the old
  cluster.

What you can do in a cluster depends on the profile and on the cluster, not on this program.
