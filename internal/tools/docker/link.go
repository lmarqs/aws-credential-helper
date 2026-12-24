package docker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/tidwall/sjson"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
	"github.com/lmarqs/aws-credential-helper/internal/files"
)

// Docker adds "docker-credential-" to this name.
const helper = "aws-credential-helper"

func IsLinked(registries []credential.Registry) (bool, error) {
	_, _, helpers, err := read()
	if err != nil {
		return false, err
	}
	for _, registry := range registries {
		if helpers[registry.Host] != helper {
			return false, nil
		}
	}
	return true, nil
}

func Link(out io.Writer, registries []credential.Registry, dryRun bool) error {
	if _, err := files.Program("docker-credential-" + helper); err != nil {
		return err
	}
	path, before, helpers, err := read()
	if err != nil {
		return err
	}
	after := before
	for _, registry := range registries {
		switch current, found := helpers[registry.Host]; {
		case current == helper:
		case !found:
			key := "credHelpers." + strings.ReplaceAll(registry.Host, ".", `\.`)
			if after, err = sjson.Set(after, key, helper); err != nil {
				return fmt.Errorf("could not change %s: %w", path, err)
			}
		default:
			return fmt.Errorf("%s already has another helper for %s", path, registry.Host)
		}
	}
	if after != before {
		if after, err = indent(after); err != nil {
			return fmt.Errorf("could not change %s: %w", path, err)
		}
	}
	return files.Update(out, "docker", path, before, after, dryRun)
}

func read() (path, text string, helpers map[string]string, err error) {
	folder, err := files.Folder("DOCKER_CONFIG", ".docker")
	if err != nil {
		return "", "", nil, err
	}
	path = filepath.Join(folder, "config.json")
	if text, err = files.Read(path); err != nil {
		return "", "", nil, err
	}
	if strings.TrimSpace(text) == "" {
		return path, text, nil, nil
	}
	var config struct {
		CredHelpers map[string]string `json:"credHelpers"`
	}
	// The error of the parser is left out, because it can quote the file.
	if json.Unmarshal([]byte(text), &config) != nil {
		return "", "", nil, fmt.Errorf("could not read %s: it is not valid for Docker", path)
	}
	return path, text, config.CredHelpers, nil
}

// indent puts back the layout that Docker uses, because sjson leaves uneven spaces.
func indent(text string) (string, error) {
	var indented bytes.Buffer
	if err := json.Indent(&indented, []byte(strings.TrimSpace(text)), "", "\t"); err != nil {
		return "", err
	}
	return indented.String() + "\n", nil
}
