package git

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"slices"
	"strings"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
	"github.com/lmarqs/aws-credential-helper/internal/files"
)

const (
	helper = "aws-credential-helper-codecommit-git"

	// settingNotFound is also what "git config" returns when there is no file.
	settingNotFound = 1
)

func IsLinked(registries []credential.Registry) (bool, error) {
	for _, registry := range registries {
		found, err := hasHelper(registry)
		if err != nil {
			return false, err
		}
		path, err := usesPath(registry)
		if err != nil {
			return false, err
		}
		if !found || path != "true" {
			return false, nil
		}
	}
	return true, nil
}

func Link(out io.Writer, registries []credential.Registry, dryRun bool) error {
	if _, err := files.Program(helper); err != nil {
		return err
	}
	for _, registry := range registries {
		message, err := link(registry, dryRun)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "git: %s for %s\n", message, registry.Host); err != nil {
			return err
		}
	}
	return nil
}

func link(registry credential.Registry, dryRun bool) (string, error) {
	linked, err := IsLinked([]credential.Registry{registry})
	if err != nil {
		return "", err
	}
	if linked {
		return "nothing to change", nil
	}
	found, err := hasHelper(registry)
	if err != nil {
		return "", err
	}
	if err := conflict(registry, found); err != nil {
		return "", err
	}
	if dryRun {
		return "dry run, nothing changed", nil
	}
	return "use the helper", add(registry, found)
}

func conflict(registry credential.Registry, hasHelper bool) error {
	existing, err := read("--get-regexp", "^"+regexp.QuoteMeta(key(registry))+`\.`)
	if err != nil {
		return err
	}
	if len(existing) > 0 && !hasHelper {
		return fmt.Errorf("your Git settings already have credential settings for %s", registry.Host)
	}
	path, err := usesPath(registry)
	if err != nil {
		return err
	}
	if path != "" {
		return fmt.Errorf("your Git settings have useHttpPath = %s for %s, and it has to be true", path, registry.Host)
	}
	return nil
}

func add(registry credential.Registry, hasHelper bool) error {
	if !hasHelper {
		// The empty value drops helpers set for every site, such as the Keychain, which would save an expiring password.
		for _, value := range []string{"", "!" + helper} {
			if _, err := config("--add", key(registry)+".helper", value); err != nil {
				return err
			}
		}
	}
	_, err := config("--add", key(registry)+".UseHttpPath", "true")
	return err
}

func key(registry credential.Registry) string { return "credential.https://" + registry.Host }

func hasHelper(registry credential.Registry) (bool, error) {
	helpers, err := read("--get-all", key(registry)+".helper")
	return slices.Contains(helpers, "!"+helper), err
}

// usesPath returns "true", "false", or no text when it is not set.
func usesPath(registry credential.Registry) (string, error) {
	values, err := read("--type=bool", "--get", key(registry)+".UseHttpPath")
	return strings.Join(values, ""), err
}

// read also covers the files that the settings include.
func read(args ...string) ([]string, error) {
	return config(append([]string{"--includes"}, args...)...)
}

// config returns the lines that "git config" prints, and none when a setting does not exist.
func config(args ...string) ([]string, error) {
	program, err := files.Program("git")
	if err != nil {
		return nil, err
	}
	output, err := exec.Command(program, append([]string{"config", "--global"}, args...)...).Output()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		if exit.ExitCode() == settingNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("git config failed: %s", strings.TrimSpace(string(exit.Stderr)))
	}
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(string(output), "\n"), "\n"), nil
}
