// Package git speaks to Git's credential helpers: https://git-scm.com/docs/gitcredentials
package git

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
)

// Answer says nothing about a request that is not ours, and Git then asks its next helper.
func Answer(ctx context.Context, action string, in io.Reader, out io.Writer, registries []credential.Registry, source credential.CodeCommit) error {
	request, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	fields := map[string]string{}
	for line := range strings.Lines(string(request)) {
		if key, value, found := strings.Cut(strings.TrimRight(line, "\r\n"), "="); found {
			fields[key] = value
		}
	}
	if action != "get" || fields["protocol"] != "https" {
		return nil
	}
	registry, err := credential.Find(registries, fields["host"])
	if err != nil {
		return nil
	}
	if fields["path"] == "" {
		return errors.New("no repository in the request, set credential.useHttpPath to true in Git for " + registry.Host)
	}
	found, err := source.CodeCommit(ctx, registry, fields["path"])
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "username=%s\npassword=%s\n", found.Username, string(found.Secret))
	return err
}
