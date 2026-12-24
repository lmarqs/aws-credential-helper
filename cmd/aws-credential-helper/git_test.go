package main

import (
	"regexp"
	"strings"
	"testing"
)

const (
	gitHost     = "git-codecommit.us-east-1.amazonaws.com"
	gitSettings = "codecommit:\n  - registry: https://" + gitHost + "\n"
	gitHelper   = "aws-credential-helper-codecommit-git"
	gitRequest  = "protocol=https\nhost=" + gitHost + "\npath=v1/repos/example\n"
)

func TestGitFill(t *testing.T) {
	h := newHome(t, gitSettings)
	h.link(t)
	got := h.run(t, gitRequest+"\n", nil, "git", "credential", "fill")
	if !strings.Contains(got.stdout, "username=SHELLKEYS\n") || !regexp.MustCompile(`(?m)^password=\d{8}T\d{6}Z[0-9a-f]{64}$`).MatchString(got.stdout) {
		t.Errorf("got %+v", got)
	}
}

func TestGitIgnoresOthers(t *testing.T) {
	h := newHome(t, gitSettings)
	for action, request := range map[string]string{
		"get": "protocol=https\nhost=github.com\npath=a/b\n", "store": gitRequest, "erase": gitRequest,
	} {
		if got := h.run(t, request, nil, gitHelper, action); got.code != 0 || got.stdout != "" {
			t.Errorf("%s: %+v", action, got)
		}
	}
	if got := h.run(t, strings.Replace(gitRequest, "https", "http", 1), nil, gitHelper, "get"); got.stdout != "" {
		t.Errorf("sent a password without encryption: %+v", got)
	}
}

func TestGitWithoutPath(t *testing.T) {
	got := newHome(t, gitSettings).run(t, "protocol=https\nhost="+gitHost+"\n", nil, gitHelper, "get")
	if got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, "useHttpPath") {
		t.Errorf("got %+v", got)
	}
}

func TestGitLink(t *testing.T) {
	h := newHome(t, gitSettings)
	h.wantStatus(t, "git       unlinked\n")
	h.link(t, "--dry-run")
	if got := h.read(t, "gitconfig"); got != "" {
		t.Error("a dry run wrote", got)
	}
	h.link(t)
	h.link(t)
	got := h.run(t, "", nil, "git", "config", "--global", "--get-all", "credential.https://"+gitHost+".helper")
	if got.stdout != "\n!"+gitHelper+"\n" {
		t.Errorf("got %+v", got)
	}
	h.wantStatus(t, "git       linked\n")
}

func TestGitLinkStops(t *testing.T) {
	h := newHome(t, gitSettings)
	h.write(t, "gitconfig", "[credential \"https://"+gitHost+"\"]\n\tusername = hidden\n")
	h.wantStop(t, "git", "gitconfig", "already have credential settings for "+gitHost)
}
