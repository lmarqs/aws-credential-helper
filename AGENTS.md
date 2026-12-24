# aws-credential-helper

A Go program that gives Docker, Helm, pnpm, uv, kubectl and Git a temporary AWS credential when they ask for one.

## Commands

- `mise run lint` and `mise run test`: run both before each commit. They need no AWS account.
- `mise run fmt`: formats the code.
- `mise run build`: builds the program into `dist/`.

## Boundaries

- Always start commit messages with a type, such as `fix:` or `docs:`. It decides the next version.
- Ask before you push or merge to `main`, because it can publish a release.
- Never put real account numbers, company names or paths from someone's computer in the repository. It is public.
- Never run `link` on the person's real files to test it. The tests use temporary folders.

## Read when needed

- Before you change code, read [the coding standards](docs/standards.md).
- To find where code belongs or to add a tool, read [the architecture](docs/architecture.md) and
  [the development guide](docs/development.md).
- Before you change how something works, check [the decisions](docs/decisions/README.md).
- Before you write a page or name something, read [the docs map](docs/README.md) and [the glossary](docs/glossary.md).
- To create or remove a worktree, read [its guide](.worktrees/README.md).
