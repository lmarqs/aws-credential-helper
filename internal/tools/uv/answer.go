// Package uv speaks to uv, which runs "keyring get <url> <username>": https://docs.astral.sh/uv
package uv

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
)

// IsRequest says whether uv could be asking for a password.
func IsRequest(args []string) bool { return len(args) == 3 && args[0] == "get" }

// Answer returns credential.ErrNotConfigured for a request that belongs to another keyring.
func Answer(ctx context.Context, args []string, out io.Writer, registries []credential.Packages, source credential.CodeArtifact) error {
	// A token is never sent without encryption.
	if !IsRequest(args) || strings.HasPrefix(args[1], "http://") {
		return fmt.Errorf("this password is %w", credential.ErrNotConfigured)
	}
	registry, err := credential.Find(registries, args[1])
	if err != nil {
		return err
	}
	found, err := source.CodeArtifact(ctx, registry)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(found.Secret))
	return err
}

// OtherKeyring returns the keyring that this one hides, or no text when there is none.
func OtherKeyring() string {
	for _, folder := range filepath.SplitList(os.Getenv("PATH")) {
		if found, err := exec.LookPath(filepath.Join(folder, "keyring")); err == nil && !isOurs(found) && !isShim(found) {
			return found
		}
	}
	return ""
}

// isShim says whether a program is a link to mise, which would start this one again.
func isShim(path string) bool {
	target, err := filepath.EvalSymlinks(path)
	return err == nil && filepath.Base(target) == "mise"
}

// isOurs says whether a program is this one, under another name.
func isOurs(path string) bool {
	self, err := os.Executable()
	if err != nil {
		return false
	}
	self, err = filepath.EvalSymlinks(self)
	if err != nil {
		return false
	}
	target, err := filepath.EvalSymlinks(path)
	return err == nil && target == self
}
