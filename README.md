# aws-credential-helper

Gives Docker, Helm, pnpm, uv, kubectl and Git the temporary AWS passwords they need, so nobody has to run
`docker login` or `aws codeartifact login`. Each tool calls a helper when it needs a password, and the helper gets one
from AWS with the login that the shell already has. It never signs in for you.

Proof of concept, tested only on macOS. It is one program with several names, and needs neither the AWS CLI nor
`aws-vault`.

## Set it up

1. Install it with [mise](https://mise.jdx.dev):

   ```bash
   mise use -g github:lmarqs/aws-credential-helper
   ```

2. Write `~/.config/aws-credential-helper/config.yaml` with the sections you need:

   ```yaml
   ecr:
     - registry: 123456789012.dkr.ecr.us-east-1.amazonaws.com
       # Optional. Without this line, the login of the shell is used.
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

The login of the shell can come from `AWS_PROFILE`, the `AWS_*` variables or a command such as
`aws-vault exec my-profile -- docker pull …`. [Settings](docs/features/settings.md) says which login is used, and what
counts as a mistake in the file.

## Commands

| Command | What it does |
| --- | --- |
| `link [tool...]` | Connects the tools to the helper. It only adds to their files, and accepts `--dry-run` |
| `status [tool...]` | Says whether each tool is `linked` or `unlinked` |
| `version` | Prints the version |

Without a tool, `link` and `status` cover every tool with a section in the settings, but `link` leaves `kubectl` out
until you name it. [Their page](docs/features/link-and-status.md) says what they change and how to undo it.

## Tools

| Tool | Section | Good to know |
| --- | --- | --- |
| [`docker`](docs/features/docker.md) | `ecr` | Covers Helm too |
| [`pnpm`](docs/features/pnpm.md) | `codeartifact`, `/npm/` addresses | Needs pnpm 12, and supports one address |
| [`uv`](docs/features/uv.md) | `codeartifact`, `/pypi/` addresses | The index URL in your project needs a user name: `https://aws@example-…` |
| [`kubectl`](docs/features/kubectl.md) | `eks` | Linked only by name |
| [`git`](docs/features/git.md) | `codecommit` | GitHub and other sites are not affected |

npm itself cannot call a helper, so it is not supported.

## Development

[mise](https://mise.jdx.dev) installs Go, the linters and [the-cook](https://github.com/lmarqs/the-cook):

```bash
mise install
mise run lint
mise run test
mise run build    # writes to dist/
```

[docs/](docs/README.md) holds the architecture, the decisions and the glossary. Each branch has its own folder, as
[.worktrees/README.md](.worktrees/README.md) explains. A merge to `main` makes a release when a commit since the last
one is a `feat:`, a `fix:` or a breaking change.
