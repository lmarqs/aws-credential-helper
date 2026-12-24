package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lmarqs/aws-credential-helper/internal/fakeaws"
)

const (
	program     = "aws-credential-helper"
	ecrHost     = "123456789012.dkr.ecr.eu-west-1.amazonaws.com"
	ecrSettings = "ecr:\n  - registry: " + ecrHost + "\n"
	packageHost = "example-123456789012.d.codeartifact.us-east-1.amazonaws.com"
	packageKey  = "SHELLKEYS:us-east-1:example:123456789012:0"
)

var built string

func TestMain(m *testing.M) {
	folder, err := os.MkdirTemp("", "aws-credential-helper-")
	if err != nil {
		panic(err)
	}
	built = folder
	if output, err := exec.Command("../../.mise/tasks/build", folder).CombinedOutput(); err != nil {
		fmt.Printf("%s%v\n", output, err)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(folder)
	os.Exit(code)
}

// home is a person's computer. Its bin holds a link to every program name.
type home struct {
	dir, bin string
	env      []string
}

type result struct {
	stdout, stderr string
	code           int
}

func newHome(t *testing.T, config string) *home {
	t.Helper()
	t.Parallel() // Every test has its own files and environment.
	dir := t.TempDir()
	h := &home{dir: dir, bin: filepath.Join(dir, "bin")}
	h.env = []string{
		"HOME=" + dir,
		"PATH=" + h.bin + ":/usr/bin:/bin",
		"DOCKER_CONFIG=" + h.path("docker"),
		"PNPM_CONFIG_HOME=" + h.path("pnpm"),
		"XDG_CONFIG_HOME=" + h.path("xdg"),
		"KUBECONFIG=" + h.path("kubeconfig"),
		"GIT_CONFIG_GLOBAL=" + h.path("gitconfig"),
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
		"AWS_CREDENTIAL_HELPER_CONFIG=" + h.path("config.yaml"),
		"AWS_CONFIG_FILE=" + h.path("none"),
		"AWS_SHARED_CREDENTIALS_FILE=" + h.path("none"),
		"AWS_EC2_METADATA_DISABLED=true",
		"AWS_ENDPOINT_URL=" + fakeaws.New(t),
		"AWS_ACCESS_KEY_ID=SHELLKEYS",
		"AWS_SECRET_ACCESS_KEY=x",
	}
	h.write(t, "config.yaml", config)
	if err := os.Mkdir(h.bin, 0o755); err != nil {
		t.Fatal(err)
	}
	names, err := os.ReadDir(built)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if err := os.Symlink(filepath.Join(built, name.Name()), filepath.Join(h.bin, name.Name())); err != nil {
			t.Fatal(err)
		}
	}
	return h
}

func (h *home) path(name string) string { return filepath.Join(h.dir, name) }

func (h *home) write(t *testing.T, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(h.path(name)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(h.path(name), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// read returns no text for a file that does not exist.
func (h *home) read(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(h.path(name))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return string(content)
}

func (h *home) run(t *testing.T, stdin string, env []string, name string, args ...string) result {
	t.Helper()
	path := filepath.Join(h.bin, name)
	if _, err := os.Lstat(path); err != nil {
		path = name
	}
	command := exec.CommandContext(t.Context(), path, args...)
	command.Env = append(append([]string{}, h.env...), env...)
	command.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited {
		t.Fatal(err)
	}
	return result{stdout.String(), stderr.String(), command.ProcessState.ExitCode()}
}

// link runs "aws-credential-helper link" and stops the test when it fails.
func (h *home) link(t *testing.T, args ...string) result {
	t.Helper()
	got := h.run(t, "", nil, program, append([]string{"link"}, args...)...)
	if got.code != 0 {
		t.Fatalf("link failed: %+v", got)
	}
	return got
}

// wantStop checks that link fails with a message, leaves a file alone and does not show what it holds.
func (h *home) wantStop(t *testing.T, tool, file, message string) {
	t.Helper()
	before := h.read(t, file)
	got := h.run(t, "", nil, program, "link", tool)
	if got.code != 1 || !strings.Contains(got.stderr, message) || strings.Contains(got.stdout+got.stderr, "hidden") {
		t.Errorf("got %+v, want %q", got, message)
	}
	if after := h.read(t, file); after != before {
		t.Errorf("%s changed to %q", file, after)
	}
}

func (h *home) wantStatus(t *testing.T, want string) {
	t.Helper()
	if got := h.run(t, "", nil, program, "status"); got.stdout != want || got.code != 0 {
		t.Errorf("got %+v, want %q", got, want)
	}
}
