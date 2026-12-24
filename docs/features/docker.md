---
description: Explains how Docker and Helm get a password for ECR, and what they do with other registries.
audience: Whoever pulls or pushes images or charts in ECR
keywords: [docker login, credHelpers, no basic auth credentials]
---
# Docker and Helm

Docker asks the helper for a password when it contacts an ECR registry in the settings, so `docker login` is not needed.
Helm has no setting of its own: it reads Docker's file, so one link covers both.

`link docker` adds one line per registry to `credHelpers` in `~/.docker/config.json`, or in the folder in
`DOCKER_CONFIG`:

```json
"credHelpers": { "123456789012.dkr.ecr.us-east-1.amazonaws.com": "aws-credential-helper" }
```

- Other registries, such as Docker Hub, keep the login they have.
- For the registries in the settings, the helper saves and deletes nothing on `docker login` and `docker logout`.
- The name of an image says which registry it comes from, and the helper cannot change that. To get `redis` through an
  ECR cache, write the address of the cache in the image's name.
