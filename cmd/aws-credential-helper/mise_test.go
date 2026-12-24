package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// useMise moves the programs to a folder with a version in its name, as mise does. Its "latest" link has a target.
func (h *home) useMise(t *testing.T, latest string) string {
	t.Helper()
	tool := h.path("mise/installs/aws-credential-helper")
	if err := os.MkdirAll(filepath.Join(tool, "1.2.3"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(h.bin, filepath.Join(tool, "1.2.3", "bin")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(latest, filepath.Join(tool, "latest")); err != nil {
		t.Fatal(err)
	}
	h.bin = filepath.Join(tool, "1.2.3", "bin")
	h.env = append(h.env, "PATH="+h.bin+":/usr/bin:/bin")
	return tool
}

func TestPnpmLinkSurvivesAnUpgradeWithMise(t *testing.T) {
	h := newHome(t, npmSettings)
	tool := h.useMise(t, "1.2.3")
	h.link(t)
	if got := h.read(t, pnpmFile); !strings.Contains(got, ":tokenHelper="+tool+"/latest/bin/"+pnpmHelper+"\n") {
		t.Error(got)
	}
	h.wantStatus(t, "pnpm      linked\n")
}

func TestPnpmLinkUsesThePinnedVersion(t *testing.T) {
	h := newHome(t, npmSettings)
	h.useMise(t, "2.0.0")
	h.link(t)
	if got := h.read(t, pnpmFile); !strings.Contains(got, ":tokenHelper="+h.bin+"/"+pnpmHelper+"\n") {
		t.Error(got)
	}
}

func TestUvSkipsTheShimOfMise(t *testing.T) {
	h := newHome(t, uvSettings)
	h.link(t)
	h.addProgram(t, "mise-bin/mise", "echo shim")
	h.addProgram(t, "later/keyring", "echo mine")
	if err := os.Mkdir(h.path("shims"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(h.path("mise-bin/mise"), h.path("shims/keyring")); err != nil {
		t.Fatal(err)
	}
	path := []string{"PATH=" + h.bin + ":" + h.path("shims") + ":" + h.path("later") + ":/usr/bin:/bin"}
	if got := h.run(t, "", path, "keyring", "get", "https://pypi.example", "u"); got.stdout != "mine\n" {
		t.Errorf("got %+v", got)
	}
}

func TestVersion(t *testing.T) {
	if got := newHome(t, "").run(t, "", nil, program, "version"); got.stdout != "aws-credential-helper dev\n" || got.code != 0 {
		t.Errorf("got %+v", got)
	}
}
