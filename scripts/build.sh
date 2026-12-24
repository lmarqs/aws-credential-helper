#!/usr/bin/env bash
# Builds the program and links the names that each tool calls. Usage: scripts/build.sh [folder]
set -euo pipefail
folder="${1:-dist}"
mkdir -p "$folder"
folder="$(cd "$folder" && pwd)"
cd "$(dirname "$0")/.."
go build -trimpath -o "$folder/aws-credential-helper" ./cmd/aws-credential-helper
for name in docker-credential-aws-credential-helper \
  aws-credential-helper-{ecr-docker,codeartifact-pnpm,codeartifact-uv,eks-kubectl,codecommit-git}; do
  ln -sf aws-credential-helper "$folder/$name"
done
