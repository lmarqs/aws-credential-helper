---
description: Explains how Docker and Helm get a password for ECR, and what they do with other registries.
audience: Whoever pulls or pushes images or charts in ECR
keywords: [docker login, credHelpers, no basic auth credentials]
---
# Docker and Helm

Docker asks the helper for a password when it contacts an ECR registry in the settings, so `docker login` is not needed.
Helm reads Docker's file, so one link covers both.

## Set it up

1. Add the registry to `ecr` in the [settings](settings.md).
2. Run `aws-credential-helper link docker`.

## What `link` adds

One line per registry in `credHelpers`:

```json
"credHelpers": { "123456789012.dkr.ecr.us-east-1.amazonaws.com": "aws-credential-helper" }
```

The file is `~/.docker/config.json`, or `config.json` in the folder in `DOCKER_CONFIG`.

## Other registries

Docker Hub and the others keep the login they have.

## Limits

- **The helper cannot change where an image comes from.** The image's name says it. To get `redis` through an ECR cache,
  write the address of the cache in the name.
- **`docker login` and `docker logout` have no effect** on the registries in the settings.
