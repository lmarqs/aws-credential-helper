package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

const dockerHelper = "docker-credential-aws-credential-helper"

func TestDockerGet(t *testing.T) {
	h := newHome(t, ecrSettings)
	for _, name := range []string{dockerHelper, "aws-credential-helper-ecr-docker"} {
		got := h.run(t, "https://"+ecrHost+"/v2/\n", nil, name, "get")
		var reply map[string]string
		if err := json.Unmarshal([]byte(got.stdout), &reply); err != nil {
			t.Fatal(got, err)
		}
		if len(reply) != 3 || reply["ServerURL"] != "https://"+ecrHost+"/v2/" || reply["Username"] != "AWS" || reply["Secret"] != "SHELLKEYS:eu-west-1" {
			t.Error(name, reply)
		}
	}
}

func TestDockerGetUnknown(t *testing.T) {
	got := newHome(t, ecrSettings).run(t, "ghcr.io", nil, dockerHelper, "get")
	if got.code != 1 || got.stdout != "credentials not found in native keychain\n" {
		t.Errorf("got %+v", got)
	}
}

func TestDockerGetFailedLogin(t *testing.T) {
	got := newHome(t, ecrSettings).run(t, ecrHost, []string{"AWS_ACCESS_KEY_ID=DENIED"}, dockerHelper, "get")
	if got.code != 1 || !strings.Contains(got.stdout, "aws-credential-helper: no access to "+ecrHost) {
		t.Errorf("got %+v", got)
	}
}

func TestDockerWithoutSettingsFile(t *testing.T) {
	h := newHome(t, ecrSettings)
	if err := os.Remove(h.path("config.yaml")); err != nil {
		t.Fatal(err)
	}
	if got := h.run(t, ecrHost, nil, dockerHelper, "get"); got.code != 1 || !strings.Contains(got.stdout, h.path("config.yaml")) {
		t.Errorf("get: %+v", got)
	}
	for action, stdout := range map[string]string{"store": "", "erase": "", "list": "{}\n"} {
		if got := h.run(t, "{}", nil, dockerHelper, action); got.code != 0 || got.stdout != stdout {
			t.Errorf("%s: %+v", action, got)
		}
	}
}

func TestDockerLinkOnlyAdds(t *testing.T) {
	h := newHome(t, ecrSettings)
	h.write(t, "docker/config.json", `{"z": 1, "auths": {"ghcr.io": {"auth": "hidden"}}, "credHelpers": {"gcr.io": "gcloud"}, "a": "é<"}`)
	got := h.link(t)
	want := `{
	"z": 1,
	"auths": {
		"ghcr.io": {
			"auth": "hidden"
		}
	},
	"credHelpers": {
		"gcr.io": "gcloud",
		"` + ecrHost + `": "aws-credential-helper"
	},
	"a": "é<"
}
`
	if text := h.read(t, "docker/config.json"); text != want {
		t.Error(text)
	}
	if strings.Contains(got.stdout+got.stderr, "hidden") {
		t.Error(got)
	}
	if again := h.link(t); !strings.Contains(again.stdout, "docker: nothing to change") {
		t.Error(again)
	}
}

func TestDockerLinkStops(t *testing.T) {
	h := newHome(t, ecrSettings)
	h.write(t, "docker/config.json", `{"credHelpers": {"`+ecrHost+`": "ecr-login"}}`)
	h.wantStop(t, "docker", "docker/config.json", "already has another helper for "+ecrHost)
	h.write(t, "docker/config.json", `{ "auth": "hidden", broken`)
	h.wantStop(t, "docker", "docker/config.json", "not valid")
}

func TestStatus(t *testing.T) {
	h := newHome(t, ecrSettings)
	h.wantStatus(t, "docker    unlinked\n")
	h.link(t)
	h.wantStatus(t, "docker    linked\n")
}

func TestArguments(t *testing.T) {
	h := newHome(t, ecrSettings)
	h.link(t, "docker", "--dry-run")
	h.link(t, "--dry-run", "docker")
	if text := h.read(t, "docker/config.json"); text != "" {
		t.Error("a dry run wrote", text)
	}
	for _, test := range []struct {
		args    []string
		message string
	}{
		{nil, "usage:"},
		{[]string{"nope"}, "usage:"},
		{[]string{"link", "nope"}, "unknown tool: nope"},
		{[]string{"link", "--nope"}, "unknown option: --nope"},
		{[]string{"status", "--dry-run"}, "unknown option: --dry-run"},
	} {
		if got := h.run(t, "", nil, program, test.args...); got.code != 1 || !strings.Contains(got.stderr, test.message) {
			t.Errorf("%v: got %+v", test.args, got)
		}
	}
	if got := h.run(t, "", nil, program, "--help"); got.code != 0 || !strings.Contains(got.stdout, "usage:") {
		t.Errorf("--help: got %+v", got)
	}
	h.write(t, "config.yaml", "")
	if got := h.run(t, "", nil, program, "link"); got.code != 1 || !strings.Contains(got.stderr, "nothing configured in "+h.path("config.yaml")) {
		t.Errorf("got %+v", got)
	}
	if got := h.run(t, "", nil, program, "link", "docker"); got.code != 1 || !strings.Contains(got.stderr, "nothing for docker in "+h.path("config.yaml")) {
		t.Errorf("got %+v", got)
	}
}
