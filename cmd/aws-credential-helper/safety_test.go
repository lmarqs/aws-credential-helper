package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func (h *home) wantState(t *testing.T, tool, state string) {
	t.Helper()
	if got := h.run(t, "", nil, program, "status", tool); got.code != 0 || !strings.HasSuffix(got.stdout, " "+state+"\n") {
		t.Errorf("got %+v, want %s", got, state)
	}
}

func TestKubectlStopsWhenAClusterMovesToAnotherRegion(t *testing.T) {
	h := newHome(t, eksSettings)
	h.link(t, "kubectl")
	h.write(t, "config.yaml", strings.Replace(eksSettings, "us-east-1", "eu-west-1", 1))
	h.wantState(t, "kubectl", "unlinked")
	h.wantStop(t, "kubectl", "kubeconfig", "another context or user named example-dev")
}

func TestKubectlStopsForAContextInAnotherFile(t *testing.T) {
	h := newHome(t, eksSettings)
	h.write(t, "b", "contexts:\n- name: example-dev\n  context: {cluster: mine, user: mine}\n")
	env := []string{"KUBECONFIG=" + h.path("a") + ":" + h.path("b")}
	got := h.run(t, "", env, program, "link", "kubectl")
	if got.code != 1 || !strings.Contains(got.stderr, h.path("b")+" already has another context") || h.read(t, "a") != "" {
		t.Errorf("got %+v", got)
	}
}

func TestDryRunOfKubectlAndPnpm(t *testing.T) {
	h := newHome(t, eksSettings+npmSettings)
	h.link(t, "kubectl", "pnpm", "--dry-run")
	if h.read(t, "kubeconfig") != "" || h.read(t, pnpmFile) != "" {
		t.Error("a dry run wrote")
	}
}

func TestTwoCopiesOfTheProgramDoNotCallEachOther(t *testing.T) {
	h := newHome(t, uvSettings)
	h.link(t)
	content, err := os.ReadFile(built + "/" + program)
	if err != nil {
		t.Fatal(err)
	}
	h.write(t, "second/keyring", string(content))
	if err := os.Chmod(h.path("second/keyring"), 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, h.path("bin/keyring"), "get", "https://other.example", "u")
	command.Env = append(append([]string{}, h.env...), "PATH="+h.bin+":"+h.path("second"))
	_ = command.Run()
	if code := command.ProcessState.ExitCode(); code != 1 {
		t.Error("expected exit 1, got", command.ProcessState)
	}
}

func TestUvKeyWithQuotesAndByteOrderMark(t *testing.T) {
	h := newHome(t, uvSettings)
	h.write(t, uvFile, "\"keyring-provider\" = \"disabled\"\n")
	h.wantStop(t, "uv", uvFile, "already sets another keyring-provider")
	h.write(t, uvFile, "\ufeffnative-tls = true\n")
	h.link(t)
	if got := h.read(t, uvFile); got != "\ufeffkeyring-provider = \"subprocess\"\nnative-tls = true\n" {
		t.Errorf("%q", got)
	}
}

func TestUvStopsWhenAnotherKeyringComesFirst(t *testing.T) {
	h := newHome(t, uvSettings)
	h.addProgram(t, "early/keyring", "echo mine")
	got := h.run(t, "", []string{"PATH=" + h.path("early") + ":" + h.bin + ":/usr/bin:/bin"}, program, "link", "uv")
	if got.code != 1 || !strings.Contains(got.stderr, h.path("early/keyring")) || h.read(t, uvFile) != "" {
		t.Errorf("got %+v", got)
	}
}

func TestUvRefusesHTTP(t *testing.T) {
	h := newHome(t, uvSettings)
	h.link(t)
	if got := h.run(t, "", nil, "keyring", "get", "http://"+packageHost+"/pypi/private/simple/", "aws"); got.code != 1 || got.stdout != "" {
		t.Errorf("got %+v", got)
	}
}

func TestUvWithoutSettingsFile(t *testing.T) {
	h := newHome(t, uvSettings)
	h.link(t)
	if err := os.Remove(h.path("config.yaml")); err != nil {
		t.Fatal(err)
	}
	if got := h.run(t, "", nil, "keyring", "get", "service", "me"); got.code != 1 || !strings.Contains(got.stderr, h.path("config.yaml")) {
		t.Errorf("got %+v", got)
	}
	h.addProgram(t, "later/keyring", "echo mine")
	path := []string{"PATH=" + h.bin + ":" + h.path("later") + ":/usr/bin:/bin"}
	if got := h.run(t, "", path, "keyring", "get", "service", "me"); got.stdout != "mine\n" {
		t.Errorf("got %+v", got)
	}
}

func TestGitNeedsUseHttpPath(t *testing.T) {
	h := newHome(t, gitSettings)
	h.link(t)
	key := "credential.https://" + gitHost + ".useHttpPath"
	h.run(t, "", nil, "git", "config", "--global", "--unset", key)
	h.wantState(t, "git", "unlinked")
	h.link(t)
	h.wantState(t, "git", "linked")
	if got := h.read(t, "gitconfig"); strings.Count(got, "!"+gitHelper) != 1 {
		t.Error(got)
	}
	h.run(t, "", nil, "git", "config", "--global", key, "false")
	h.wantStop(t, "git", "gitconfig", "useHttpPath")
}

func TestGitSeesIncludedFiles(t *testing.T) {
	h := newHome(t, gitSettings)
	h.write(t, "more", "[credential \"https://"+gitHost+"\"]\n\thelper = other\n")
	h.write(t, "gitconfig", "[include]\n\tpath = "+h.path("more")+"\n")
	h.wantStop(t, "git", "gitconfig", "already have credential settings for "+gitHost)
}

func TestDockerKeepsAnEmptyHelper(t *testing.T) {
	h := newHome(t, ecrSettings)
	h.write(t, "docker/config.json", `{"credHelpers": {"`+ecrHost+`": ""}}`)
	h.wantStop(t, "docker", "docker/config.json", "already has another helper")
}

func TestStatusShowsEveryToolBesidesAMistake(t *testing.T) {
	h := newHome(t, npmSettings+"  - registry: https://"+packageHost+"/npm/other/\n"+gitSettings)
	got := h.run(t, "", nil, program, "status")
	if got.code != 1 || got.stdout != "git       unlinked\n" || !strings.Contains(got.stderr, "exactly one npm registry") {
		t.Errorf("got %+v", got)
	}
	h.write(t, "config.yaml", npmSettings)
	if err := os.Remove(h.path("bin/" + pnpmHelper)); err != nil {
		t.Fatal(err)
	}
	h.wantState(t, "pnpm", "unlinked")
}
