// Package pnpm speaks to pnpm 12, through its tokenHelper: https://pnpm.io/npmrc
package pnpm

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
)

func Answer(ctx context.Context, out io.Writer, registries []credential.Packages, source credential.CodeArtifact) error {
	registry, err := only(registries)
	if err != nil {
		return err
	}
	_, text, err := read()
	if err != nil {
		return err
	}
	// pnpm does not say which registry it needs. After a change of settings, it would send this token to the old one.
	if linked := linkedAddresses(text); len(linked) != 1 || linked[0] != address(registry) {
		return errors.New("pnpm is linked to another registry, run: aws-credential-helper link pnpm")
	}
	found, err := source.CodeArtifact(ctx, registry)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(found.Secret))
	return err
}

func only(registries []credential.Packages) (credential.Packages, error) {
	if len(registries) != 1 {
		return credential.Packages{}, fmt.Errorf("the settings need exactly one npm registry, and have %d", len(registries))
	}
	return registries[0], nil
}
