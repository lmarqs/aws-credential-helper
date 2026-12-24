package pnpm

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
	"github.com/lmarqs/aws-credential-helper/internal/files"
)

const helper = "aws-credential-helper-codeartifact-pnpm"

var linkedLine = regexp.MustCompile(`(?m)^\s*(//.*):tokenHelper\s*=.*/` + helper + `\s*$`)

type setting struct{ key, value string }

func IsLinked(registries []credential.Packages) (bool, error) {
	if _, err := only(registries); err != nil {
		return false, err
	}
	wanted, helperNotInPath := settings(registries)
	if helperNotInPath != nil {
		return false, nil
	}
	_, text, err := read()
	if err != nil {
		return false, err
	}
	current := parse(text)
	for _, s := range wanted {
		if current[s.key] != s.value {
			return false, nil
		}
	}
	return true, nil
}

func Link(out io.Writer, registries []credential.Packages, dryRun bool) error {
	wanted, err := settings(registries)
	if err != nil {
		return err
	}
	path, before, err := read()
	if err != nil {
		return err
	}
	ours := address(registries[0])
	for _, old := range linkedAddresses(before) {
		if old != ours {
			return fmt.Errorf("delete the lines for %s from %s, then link again", old, path)
		}
	}
	current := parse(before)
	if _, found := current[ours+":_authToken"]; found {
		return fmt.Errorf("%s already sets %s:_authToken", path, ours)
	}
	after := before
	for _, s := range wanted {
		value, found := current[s.key]
		if found && value != s.value {
			return fmt.Errorf("%s already sets %s", path, s.key)
		}
		if !found {
			after = addLine(after, s.key+"="+s.value)
		}
	}
	return files.Update(out, "pnpm", path, before, after, dryRun)
}

func addLine(text, line string) string {
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + line + "\n"
}

func settings(registries []credential.Packages) ([]setting, error) {
	registry, err := only(registries)
	if err != nil {
		return nil, err
	}
	program, err := files.Program(helper)
	if err != nil {
		return nil, err
	}
	var wanted []setting
	for _, scope := range registry.Scopes {
		wanted = append(wanted, setting{scope + ":registry", registry.URL})
	}
	if len(wanted) == 0 {
		wanted = []setting{{"registry", registry.URL}}
	}
	return append(wanted, setting{address(registry) + ":tokenHelper", files.Lasting(program)}), nil
}

// address is how pnpm names a registry in its settings.
func address(registry credential.Packages) string {
	return strings.TrimPrefix(registry.URL, "https:")
}

func linkedAddresses(text string) []string {
	var addresses []string
	for _, found := range linkedLine.FindAllStringSubmatch(text, -1) {
		addresses = append(addresses, found[1])
	}
	return addresses
}

func parse(text string) map[string]string {
	current := map[string]string{}
	for line := range strings.Lines(text) {
		if key, value, found := strings.Cut(line, "="); found {
			current[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return current
}

func read() (path, text string, err error) {
	folder := os.Getenv("PNPM_CONFIG_HOME")
	if folder == "" {
		underHome := []string{".config"}
		if runtime.GOOS == "darwin" {
			underHome = []string{"Library", "Preferences"}
		}
		if folder, err = files.Folder("XDG_CONFIG_HOME", underHome...); err != nil {
			return "", "", err
		}
		folder = filepath.Join(folder, "pnpm")
	}
	path = filepath.Join(folder, "auth.ini")
	text, err = files.Read(path)
	return path, text, err
}
