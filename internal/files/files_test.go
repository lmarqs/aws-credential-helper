package files

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func text(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	check(t, err)
	return string(content)
}

func mode(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	check(t, err)
	return info.Mode().Perm()
}

func TestUpdateKeepsSymlinkModeAndBackup(t *testing.T) {
	target, path := filepath.Join(t.TempDir(), "dotfile"), filepath.Join(t.TempDir(), "config")
	check(t, os.WriteFile(target, []byte("old"), 0o600))
	check(t, os.Chmod(target, 0o640))
	check(t, os.Symlink(target, path))

	var out bytes.Buffer
	check(t, Update(&out, "docker", path, "old", "new hidden", false))

	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Error("the symlink is gone")
	}
	if text(t, target) != "new hidden" || mode(t, target) != 0o640 {
		t.Error(text(t, target), mode(t, target))
	}
	backups, _ := filepath.Glob(path + ".bak-*")
	if len(backups) != 1 || text(t, backups[0]) != "old" || mode(t, backups[0]) != 0o640 {
		t.Error(backups)
	}
	if strings.Contains(out.String(), "hidden") || !strings.Contains(out.String(), "docker: updated "+path+"\n") {
		t.Error(out.String())
	}
}

func TestUpdateCreatesPrivateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "config")
	check(t, Update(&bytes.Buffer{}, "docker", path, "", "new", false))
	entries, _ := os.ReadDir(filepath.Dir(path))
	if text(t, path) != "new" || mode(t, path) != 0o600 || len(entries) != 1 {
		t.Error(mode(t, path), entries)
	}
}

func TestUpdateKeepsSymlinkToMissingFile(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "config")
	check(t, os.Symlink("dotfiles/config", path))
	check(t, Update(&bytes.Buffer{}, "docker", path, "", "new", false))
	if link, err := os.Readlink(path); err != nil || link != "dotfiles/config" || text(t, filepath.Join(folder, link)) != "new" {
		t.Error(link, err)
	}
}

func TestUpdateFollowsAChainOfSymlinks(t *testing.T) {
	folder := t.TempDir()
	check(t, os.MkdirAll(filepath.Join(folder, "dotfiles", "docker"), 0o755))
	check(t, os.Symlink("dotfiles/docker", filepath.Join(folder, "docker")))
	check(t, os.Symlink("../middle", filepath.Join(folder, "dotfiles", "docker", "config")))
	check(t, os.Symlink("last", filepath.Join(folder, "dotfiles", "middle")))
	check(t, Update(&bytes.Buffer{}, "docker", filepath.Join(folder, "docker", "config"), "", "new", false))
	if text(t, filepath.Join(folder, "dotfiles", "last")) != "new" {
		t.Error("wrote to the wrong file")
	}
}

func TestUpdateStopsWhenTheFileChangedMeanwhile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	check(t, os.WriteFile(path, []byte("changed"), 0o600))
	err := Update(&bytes.Buffer{}, "docker", path, "old", "new", false)
	entries, _ := os.ReadDir(filepath.Dir(path))
	if err == nil || !strings.Contains(err.Error(), "changed it meanwhile") || text(t, path) != "changed" || len(entries) != 1 {
		t.Error(err, text(t, path), entries)
	}
}

func TestUpdateThatWritesNothing(t *testing.T) {
	for name, test := range map[string]struct {
		after, message string
		dryRun         bool
	}{
		"dry run":           {"new", "docker: dry run, %s not changed\n", true},
		"nothing to change": {"old", "docker: nothing to change in %s\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config")
			check(t, os.WriteFile(path, []byte("old"), 0o600))
			var out bytes.Buffer
			check(t, Update(&out, "docker", path, "old", test.after, test.dryRun))
			entries, _ := os.ReadDir(filepath.Dir(path))
			if text(t, path) != "old" || len(entries) != 1 || out.String() != strings.Replace(test.message, "%s", path, 1) {
				t.Error(out.String(), entries)
			}
		})
	}
}

func TestRead(t *testing.T) {
	folder := t.TempDir()
	if _, err := Read(folder); err == nil || !strings.Contains(err.Error(), folder) {
		t.Errorf("got %v", err)
	}
	if got, err := Read(filepath.Join(folder, "none")); got != "" || err != nil {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestProgram(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := Program("nope"); err == nil || err.Error() != "nope is not in your PATH" {
		t.Errorf("got %v", err)
	}
}

func TestFolder(t *testing.T) {
	t.Setenv("HOME", "/h")
	for value, want := range map[string]string{"/x": "/x", "": "/h/a/b"} {
		t.Setenv("SOME_FOLDER", value)
		if got, err := Folder("SOME_FOLDER", "a", "b"); got != want || err != nil {
			t.Errorf("got %s, %v", got, err)
		}
	}
}
