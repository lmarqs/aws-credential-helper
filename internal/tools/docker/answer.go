// Package docker speaks to Docker, and to Helm through Docker's settings: https://github.com/docker/docker-credential-helpers
package docker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
)

// ErrNotFound has the exact text that Docker takes as "no login for this registry". It then pulls anonymously.
var ErrNotFound = errors.New("credentials not found in native keychain")

func Answer(ctx context.Context, action string, in io.Reader, out io.Writer, registries []credential.Registry, source credential.ECR) error {
	switch action {
	case "get":
		return get(ctx, in, out, registries, source)
	case "store", "erase":
		_, err := io.Copy(io.Discard, in)
		return err
	case "list":
		_, err := fmt.Fprintln(out, "{}")
		return err
	}
	return errors.New("usage: aws-credential-helper-ecr-docker get|store|erase|list")
}

func get(ctx context.Context, in io.Reader, out io.Writer, registries []credential.Registry, source credential.ECR) error {
	request, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	server := strings.TrimSpace(string(request))
	registry, err := credential.Find(registries, server)
	if err != nil {
		return ErrNotFound
	}
	found, err := source.ECR(ctx, registry)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(struct{ ServerURL, Username, Secret string }{server, found.Username, string(found.Secret)})
}
