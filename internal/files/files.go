// Package files reads and changes the files of a person's computer.
package files

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"time"
)

var versionFolder = regexp.MustCompile(`^(.*/installs/[^/]+)/[^/]+/(.*)$`)

// Folder returns the value of an environment variable, or a folder under home when it is not set.
func Folder(variable string, underHome ...string) (string, error) {
	if value := os.Getenv(variable); value != "" {
		return value, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(append([]string{home}, underHome...)...), nil
}

// Read returns no text for a file that does not exist.
func Read(path string) (string, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("could not read %s: %w", path, err)
	}
	return string(content), nil
}

func Program(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("%s is not in your PATH", name)
	}
	return path, nil
}

// Lasting returns a path to the same program that still works after an upgrade. mise keeps each version in its own folder,
// such as installs/tool/1.2.3, and points installs/tool/latest at the newest.
func Lasting(program string) string {
	parts := versionFolder.FindStringSubmatch(program)
	if parts == nil {
		return program
	}
	latest := parts[1] + "/latest/" + parts[2]
	wanted, err := filepath.EvalSymlinks(program)
	if err != nil {
		return program
	}
	if found, err := filepath.EvalSymlinks(latest); err != nil || found != wanted {
		return program
	}
	return latest
}

// Update never prints the contents, which can hold credentials.
func Update(out io.Writer, tool, path, before, after string, dryRun bool) error {
	if before == after {
		_, err := fmt.Fprintf(out, "%s: nothing to change in %s\n", tool, path)
		return err
	}
	if dryRun {
		_, err := fmt.Fprintf(out, "%s: dry run, %s not changed\n", tool, path)
		return err
	}
	backup, err := replace(path, before, after)
	if err != nil {
		return fmt.Errorf("could not change %s: %w", path, err)
	}
	if backup != "" {
		if _, err := fmt.Fprintf(out, "%s: backup in %s\n", tool, backup); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(out, "%s: updated %s\n", tool, path)
	return err
}

// replace swaps the file in one step and returns its backup. It follows a symlink, so a dotfiles repository stays linked.
func replace(path, before, after string) (string, error) {
	target, err := resolve(path)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return "", err
	}
	current, err := Read(target)
	if err != nil {
		return "", err
	}
	if current != before {
		return "", errors.New("another program changed it meanwhile, run the command again")
	}
	saved, mode, err := backup(path, target, before)
	if err != nil {
		return "", err
	}
	written, err := write(filepath.Dir(target), filepath.Base(target)+".new-*", after, mode)
	if err != nil {
		return "", err
	}
	if err := os.Rename(written, target); err != nil {
		return "", errors.Join(err, os.Remove(written))
	}
	return saved, nil
}

// backup saves the text beside path, and returns the mode that the new file needs. A missing file has no backup.
func backup(path, target, text string) (string, fs.FileMode, error) {
	info, err := os.Stat(target)
	if errors.Is(err, fs.ErrNotExist) {
		return "", 0o600, nil
	}
	if err != nil {
		return "", 0, err
	}
	pattern := fmt.Sprintf("%s.bak-%s-*", filepath.Base(path), time.Now().Format("20060102150405"))
	saved, err := write(filepath.Dir(path), pattern, text, info.Mode().Perm())
	return saved, info.Mode().Perm(), err
}

// resolve follows symlinks, also when the last one points to a file that does not exist yet.
func resolve(path string) (string, error) {
	for range 40 {
		if folder, err := filepath.EvalSymlinks(filepath.Dir(path)); err == nil {
			path = filepath.Join(folder, filepath.Base(path))
		}
		link, notALink := os.Readlink(path)
		if notALink != nil {
			return path, nil
		}
		if !filepath.IsAbs(link) {
			link = filepath.Join(filepath.Dir(path), link)
		}
		path = link
	}
	return "", errors.New("it has too many symlinks")
}

func write(folder, pattern, text string, mode fs.FileMode) (string, error) {
	file, err := os.CreateTemp(folder, pattern)
	if err != nil {
		return "", err
	}
	_, err = file.WriteString(text)
	if err := errors.Join(err, file.Chmod(mode), file.Close()); err != nil {
		return "", errors.Join(err, os.Remove(file.Name()))
	}
	return file.Name(), nil
}
