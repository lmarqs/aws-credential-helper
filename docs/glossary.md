---
description: Defines each word that this project uses in its own way, with the synonyms it replaces.
audience: Whoever names a thing in the code, a page or a conversation
---
# Glossary

## Getting access

**Login**:
The proof of who the person is that AWS already accepted, and that the shell or a **Profile** leads to.
_Avoid_: session, AWS credentials

**Profile**:
A named way to get a **Login**, from the person's AWS settings. Its role decides what the **Login** can do.
_Avoid_: account, role

**Credential**:
A temporary password or token, with its username when it has one, that a **Login** is exchanged for and that a **Tool**
sends to one registry or cluster.
_Avoid_: login, AWS credentials

## Who asks and who answers

**Tool**:
A program that a person runs and that needs a **Credential**: Docker, Helm, pnpm, uv, kubectl or Git.
_Avoid_: client, app

**Helper**:
This program, when a **Tool** calls it for a **Credential**.
_Avoid_: plugin, agent

**Helper name**:
A name that a **Tool** calls the **Helper** by, made of the AWS service and the **Tool**, unless the **Tool** requires
another.
_Avoid_: binary, command

## Setting up

**Settings**:
The person's `config.yaml`, which says which registries and clusters the **Helper** answers for.
_Avoid_: config, configuration

**Entry**:
One **Registry** or cluster in the **Settings**, with the **Profile** it uses, if any.
_Avoid_: item, record

**Registry**:
An address in AWS that serves images, packages or Git repositories: ECR, CodeArtifact or CodeCommit.
_Avoid_: repository, index

**Scope**:
The first part of an npm package's name, such as `@example`, and the smallest group of packages that can be sent to a
**Registry**.
_Avoid_: organization, namespace

**Tool's file**:
A file that belongs to a **Tool**, such as `~/.docker/config.json`, and that a **Link** is written in.
_Avoid_: settings

**User settings**:
What a person already has in a **Tool's file**, whoever wrote it.
_Avoid_: config, old lines

**Link**:
The lines in a **Tool's file** that make the **Tool** call the **Helper**. A **Tool** is _linked_ when it has all the
lines that its **Entries** need.
_Avoid_: install, register
