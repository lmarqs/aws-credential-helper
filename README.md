# aws-credential-helper

Gives Docker, Helm, pnpm, uv, kubectl and Git the temporary AWS passwords they need, so nobody has to run
`docker login` or `aws codeartifact login`. Each tool calls a helper when it needs a password, and the helper gets one
from AWS with the profile you chose for that registry or cluster.

Proof of concept. It needs `aws-vault`, the AWS CLI, `yq` and `jq`.

## Set it up

1. Put `bin/` in your `PATH`.
2. Write `~/.config/aws-credential-helper/config.yaml` with the sections you need:

   ```yaml
   ecr:
     - registry: 123456789012.dkr.ecr.us-east-1.amazonaws.com
       profile: my-profile
   codeartifact:
     - registry: https://example-123456789012.d.codeartifact.us-east-1.amazonaws.com/npm/private/
       profile: my-profile
       # Optional. Without this line, every package comes from this registry.
       # scopes: ["@example"]
     - registry: https://example-123456789012.d.codeartifact.us-east-1.amazonaws.com/pypi/private/
       profile: my-profile
   eks:
     - cluster: example-dev
       region: us-east-1
       profile: my-profile
   codecommit:
     - registry: https://git-codecommit.us-east-1.amazonaws.com
       profile: my-profile
   ```

3. Run `aws-credential-helper link`.

## Commands

| Command | What it does |
| --- | --- |
| `link [tool...]` | Connects the tools to the helper |
| `status [tool...]` | Says whether each tool is `linked` or `unlinked`. It only reads settings, so it does not prove access to AWS |

Without a tool, they cover every tool with a section in the settings. `link` leaves `kubectl` out until you name it,
because its profiles can often change a cluster.

`link` only adds. It never removes or replaces a setting: when a file already has another one for the same registry or
cluster, it stops and names it. It backs up each file before a change, except Git's, and accepts `--dry-run`. To undo
it, delete the lines by hand; the table below says where they are.

When the AWS session has expired, one tool opens the browser and the others wait for it, for up to two minutes.

## Python version

`src/` holds a rewrite that covers Docker so far. It uses the AWS SDK, and needs no `aws-vault`, AWS CLI, `yq` or `jq`.
In its settings `profile` is optional: without it, the helper uses the AWS login of the shell, from `AWS_PROFILE`,
the `AWS_*` variables or a command such as `aws-vault exec my-profile -- docker pull …`.

```bash
uv sync
uv run aws-credential-helper link docker
uv run pytest
```

## Go version

`cmd/` and `internal/` hold a version in Go that covers all five tools. It is one program with several names, and needs
only the AWS login of the shell. As in the Python version, `profile` is optional.

```bash
scripts/build.sh                 # writes to dist/
export PATH="$PWD/dist:$PATH"
aws-credential-helper link
go test ./...
```

- These are errors in the settings: a misspelled key, two clusters with the same name, and one host with two profiles.
- It never asks for a code, so a profile with `mfa_serial` does not work unless the shell is already logged in.
- Without an AWS login, a tool can wait about five seconds, because the SDK also looks for the login of an EC2 machine.

## Tools

| Tool | Section | What `link` changes | Folder variable |
| --- | --- | --- | --- |
| `docker` | `ecr` | `credHelpers` in `~/.docker/config.json`; Helm reads it too | `DOCKER_CONFIG` |
| `pnpm` | `codeartifact`, `/npm/` addresses | Default registry, or one per scope, and `tokenHelper` in pnpm's `auth.ini` | `PNPM_CONFIG_HOME`, `XDG_CONFIG_HOME` |
| `uv` | `codeartifact`, `/pypi/` addresses | `keyring-provider` in `uv.toml`, and a `keyring` link beside `aws-credential-helper` | `XDG_CONFIG_HOME` |
| `kubectl` | `eks` | One context per cluster, with its name, in `~/.kube/config` | `KUBECONFIG` |
| `git` | `codecommit` | A helper for AWS CodeCommit in `~/.gitconfig` | `GIT_CONFIG_GLOBAL` |

- pnpm must be version 12. It does not say which registry it needs, so only one `/npm/` address is supported. To change it,
  delete the old lines and run `link pnpm` again.
- npm itself cannot call a helper, so it is not supported.
- uv asks for a password only when the index URL has a user name: `https://aws@example-…/simple/`.

The settings file can be moved with `AWS_CREDENTIAL_HELPER_CONFIG` (a file) or `XDG_CONFIG_HOME` (a folder). A program
opened outside the terminal may not have these variables, so prefer the defaults.
