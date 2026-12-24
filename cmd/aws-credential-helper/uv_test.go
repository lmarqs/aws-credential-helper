package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	uvSettings = "codeartifact:\n  - registry: https://" + packageHost + "/pypi/private/\n"
	uvFile     = "xdg/uv/uv.toml"
)

func (h *home) addProgram(t *testing.T, name, script string) {
	t.Helper()
	h.write(t, name, "#!/bin/sh\n"+script+"\n")
	if err := os.Chmod(h.path(name), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestUvLink(t *testing.T) {
	h := newHome(t, uvSettings)
	h.write(t, uvFile, "[pip]\nx = 1\n")
	h.link(t, "--dry-run")
	if _, err := os.Lstat(h.path("bin/keyring")); err == nil || h.read(t, uvFile) != "[pip]\nx = 1\n" {
		t.Error("a dry run changed something")
	}
	h.wantStatus(t, "uv        unlinked\n")

	h.link(t)
	if got := h.read(t, uvFile); got != "keyring-provider = \"subprocess\"\n[pip]\nx = 1\n" {
		t.Error(got)
	}
	keyring, err := filepath.EvalSymlinks(h.path("bin/keyring"))
	if want, _ := filepath.EvalSymlinks(filepath.Join(built, program)); err != nil || keyring != want {
		t.Error(keyring, err)
	}
	h.wantStatus(t, "uv        linked\n")
	h.link(t)
}

func TestUvLinkIgnoresTheSameKeyInATable(t *testing.T) {
	h := newHome(t, uvSettings)
	h.write(t, uvFile, "[pip]\nkeyring-provider = \"subprocess\"\n")
	h.link(t)
	if got := h.read(t, uvFile); got != "keyring-provider = \"subprocess\"\n[pip]\nkeyring-provider = \"subprocess\"\n" {
		t.Error(got)
	}
}

func TestUvLinkStops(t *testing.T) {
	h := newHome(t, uvSettings)
	h.write(t, uvFile, "keyring-provider = \"disabled\"\n")
	h.wantStop(t, "uv", uvFile, "already sets another keyring-provider")
	h.write(t, uvFile, "")
	h.addProgram(t, "bin/keyring", "echo mine")
	h.wantStop(t, "uv", uvFile, "is another program")
	if got := h.read(t, "bin/keyring"); !strings.Contains(got, "echo mine") {
		t.Error(got)
	}
}

func TestUvAnswer(t *testing.T) {
	h := newHome(t, uvSettings)
	h.link(t)
	got := h.run(t, "", nil, "keyring", "get", "https://aws@"+packageHost+"/pypi/private/simple/", "aws")
	if got.stdout != packageKey+"\n" || got.code != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestUvOtherRequests(t *testing.T) {
	h := newHome(t, uvSettings)
	h.link(t)
	for _, args := range [][]string{{"get", "https://pypi.example", "u"}, {"--version"}} {
		if got := h.run(t, "", nil, "keyring", args...); got.code != 1 || got.stdout != "" {
			t.Errorf("with no other keyring: %+v", got)
		}
	}
	h.addProgram(t, "later/keyring", `echo "other $*"`)
	path := []string{"PATH=" + h.bin + ":" + h.path("later") + ":/usr/bin:/bin"}
	for _, args := range [][]string{{"get", "https://pypi.example", "u"}, {"--version"}} {
		if got := h.run(t, "", path, "keyring", args...); got.stdout != "other "+strings.Join(args, " ")+"\n" || got.code != 0 {
			t.Errorf("got %+v", got)
		}
	}
}
