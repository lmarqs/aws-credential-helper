# aws-credential-helper

Gives Docker, Helm, pnpm, uv, kubectl and Git the temporary AWS passwords they need, so nobody has to run
`docker login` or `aws codeartifact login`. Each tool calls a helper when it needs a password, and the helper gets one
from AWS with the login that the shell already has. It never signs in for you.

Proof of concept, used so far only on macOS. It is one program with several names, and needs neither the AWS CLI nor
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

3. Connect your tools:

   ```bash
   aws-credential-helper link
   ```

   It leaves out [kubectl](docs/features/kubectl.md#set-it-up), which you connect by name after you sign in to AWS.

4. Sign in to AWS as you always do, and use your tools:

   ```bash
   aws sso login --profile my-profile
   docker pull 123456789012.dkr.ecr.us-east-1.amazonaws.com/example
   ```

[Settings](docs/features/settings.md) explains the file, and [Login](docs/features/login.md) the ways to sign in.

## Commands

| Command | What it does |
| --- | --- |
| [`link [tool...]`](docs/features/link.md) | Connects the tools to the helper. It only adds to their files |
| [`status [tool...]`](docs/features/status.md) | Says whether each tool is `linked` or `unlinked` |
| `version` | Prints the version |

## Tools

| Tool | Section | Good to know |
| --- | --- | --- |
| [`docker`](docs/features/docker.md) | `ecr` | Covers Helm too |
| [`pnpm`](docs/features/pnpm.md) | `codeartifact`, `/npm/` addresses | Needs pnpm 12, and supports one address |
| [`uv`](docs/features/uv.md) | `codeartifact`, `/pypi/` addresses | The index URL in your project needs a user name: `https://aws@example-…` |
| [`kubectl`](docs/features/kubectl.md) | `eks` | Linked only by name |
| [`git`](docs/features/git.md) | `codecommit` | GitHub and other sites are not affected |

npm itself cannot call a helper, so it is not supported.

## Learn more

- [Development](docs/development.md): build it, test it or add a tool
- [Documentation](docs/README.md): the architecture, the decisions and the glossary

## License

[Apache 2.0](LICENSE). Each release also holds the licenses of the libraries in it, in `third-party-licenses.txt`.
