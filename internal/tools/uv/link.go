package uv

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
	"github.com/lmarqs/aws-credential-helper/internal/files"
)

const (
	helper  = "aws-credential-helper-codeartifact-uv"
	setting = `keyring-provider = "subprocess"`
)

var (
	ourSetting = regexp.MustCompile(`(?m)^\s*keyring-provider\s*=\s*["']subprocess["']`)
	anySetting = regexp.MustCompile(`(?m)^\s*keyring-provider\s*=`)
	table      = regexp.MustCompile(`(?m)^\s*\[+[\w."' -]+\]+\s*(#.*)?$`)
)

func IsLinked([]credential.Packages) (bool, error) {
	_, text, err := read()
	if err != nil {
		return false, err
	}
	keyring, err := exec.LookPath("keyring")
	return err == nil && isOurs(keyring) && ourSetting.MatchString(top(text)), nil
}

func Link(out io.Writer, _ []credential.Packages, dryRun bool) error {
	program, err := files.Program(helper)
	if err != nil {
		return err
	}
	path, before, err := read()
	if err != nil {
		return err
	}
	after := before
	if !ourSetting.MatchString(top(before)) {
		if anySetting.MatchString(top(before)) {
			return fmt.Errorf("%s already sets another keyring-provider", path)
		}
		// The setting has to come before the first table of the file.
		after = setting + "\n" + before
	}
	if err := linkKeyring(out, program, dryRun); err != nil {
		return err
	}
	return files.Update(out, "uv", path, before, after, dryRun)
}

// top returns the part before the first table. The same key in a table, such as [pip], covers only some commands.
func top(text string) string {
	if first := table.FindStringIndex(text); first != nil {
		return text[:first[0]]
	}
	return text
}

func linkKeyring(out io.Writer, program string, dryRun bool) error {
	keyring := filepath.Join(filepath.Dir(program), "keyring")
	if isOurs(keyring) {
		return nil
	}
	if _, err := os.Lstat(keyring); err == nil {
		return fmt.Errorf("%s already exists and is another program", keyring)
	}
	if _, err := fmt.Fprintf(out, "uv: link %s\n", keyring); err != nil || dryRun {
		return err
	}
	return os.Symlink(program, keyring)
}

func read() (path, text string, err error) {
	folder, err := files.Folder("XDG_CONFIG_HOME", ".config")
	if err != nil {
		return "", "", err
	}
	path = filepath.Join(folder, "uv", "uv.toml")
	text, err = files.Read(path)
	return path, text, err
}
