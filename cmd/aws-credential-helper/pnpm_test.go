package main

import (
	"strings"
	"testing"
)

const (
	npmAddress  = "//" + packageHost + "/npm/private/"
	npmURL      = "https:" + npmAddress
	npmSettings = "codeartifact:\n  - registry: " + npmURL + "\n"
	pnpmHelper  = "aws-credential-helper-codeartifact-pnpm"
	pnpmFile    = "pnpm/auth.ini"
)

func (h *home) tokenHelper() string {
	return npmAddress + ":tokenHelper=" + h.bin + "/" + pnpmHelper + "\n"
}

func TestPnpmLink(t *testing.T) {
	h := newHome(t, npmSettings)
	h.wantStatus(t, "pnpm      unlinked\n")
	h.link(t)
	want := "registry=" + npmURL + "\n" + h.tokenHelper()
	if got := h.read(t, pnpmFile); got != want {
		t.Error(got)
	}
	h.wantStatus(t, "pnpm      linked\n")
	h.link(t)
	if got := h.read(t, pnpmFile); got != want {
		t.Error("the second link wrote", got)
	}
}

func TestPnpmLinkScopes(t *testing.T) {
	h := newHome(t, npmSettings+"    scopes: ['@a', '@b']\n")
	h.link(t)
	if got := h.read(t, pnpmFile); got != "@a:registry="+npmURL+"\n@b:registry="+npmURL+"\n"+h.tokenHelper() {
		t.Error(got)
	}
}

func TestPnpmLinkNoFinalNewline(t *testing.T) {
	h := newHome(t, npmSettings)
	h.write(t, pnpmFile, "x=1")
	h.link(t)
	if got := h.read(t, pnpmFile); got != "x=1\nregistry="+npmURL+"\n"+h.tokenHelper() {
		t.Error(got)
	}
}

func TestPnpmLinkStops(t *testing.T) {
	h := newHome(t, npmSettings)
	h.write(t, pnpmFile, "registry=https://other/\n")
	h.wantStop(t, "pnpm", pnpmFile, "already sets registry")
	h.write(t, pnpmFile, npmAddress+":_authToken = hidden\n")
	h.wantStop(t, "pnpm", pnpmFile, "already sets "+npmAddress+":_authToken")
}

func TestPnpmAnswer(t *testing.T) {
	h := newHome(t, npmSettings)
	if got := h.run(t, "", nil, pnpmHelper); got.code != 1 || !strings.Contains(got.stderr, "link pnpm") {
		t.Errorf("before link: %+v", got)
	}
	h.link(t)
	if got := h.run(t, "", nil, pnpmHelper); got.stdout != packageKey+"\n" || got.code != 0 {
		t.Errorf("got %+v", got)
	}
	if got := h.run(t, "", []string{"AWS_ACCESS_KEY_ID=DENIED"}, pnpmHelper); got.code != 1 || got.stdout != "" {
		t.Errorf("denied: %+v", got)
	}
}

func TestPnpmAnswerAfterRegistryChange(t *testing.T) {
	h := newHome(t, npmSettings)
	h.link(t)
	h.write(t, "config.yaml", strings.Replace(npmSettings, "/npm/private/", "/npm/other/", 1))
	if got := h.run(t, "", nil, pnpmHelper); got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, "run: aws-credential-helper link pnpm") {
		t.Errorf("got %+v", got)
	}
	h.wantStop(t, "pnpm", pnpmFile, npmAddress)
}

func TestPnpmTwoRegistries(t *testing.T) {
	h := newHome(t, npmSettings+"  - registry: https://"+packageHost+"/npm/other/\n")
	h.wantStop(t, "pnpm", pnpmFile, "exactly one npm registry")
}
