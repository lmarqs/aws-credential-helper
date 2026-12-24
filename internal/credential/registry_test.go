package credential

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestAddresses(t *testing.T) {
	r, err := NewECR("https://123456789012.dkr.ecr.eu-west-1.amazonaws.com/v2/", "p")
	if want := (Registry{"123456789012.dkr.ecr.eu-west-1.amazonaws.com", "eu-west-1", "p"}); err != nil || r != want {
		t.Errorf("got %v, %v", r, err)
	}
	r, err = NewCodeCommit("https://git-codecommit.us-east-1.amazonaws.com", "")
	if err != nil || r.Region != "us-east-1" {
		t.Errorf("got %v, %v", r, err)
	}
	p, err := NewPackages("https://my-org-123456789012.d.codeartifact.us-east-1.amazonaws.com/npm/private", nil, "")
	if err != nil || p.Domain != "my-org" || p.Account != "123456789012" || p.Region != "us-east-1" || !strings.HasSuffix(p.URL, "/npm/private/") {
		t.Errorf("got %+v, %v", p, err)
	}
	if _, err := NewECR("ghcr.io", ""); err == nil || err.Error() != "ghcr.io is not an ECR registry" {
		t.Errorf("got %v", err)
	}
}

func TestFind(t *testing.T) {
	entries := []Registry{{Host: "a.example"}, {Host: "b.example"}}
	for _, url := range []string{"b.example", "https://user@b.example/x/y\n"} {
		if got, err := Find(entries, url); err != nil || got.Host != "b.example" {
			t.Errorf("%q: got %v, %v", url, got, err)
		}
	}
	if _, err := Find(entries, "xb.example"); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("got %v", err)
	}
}

func TestSecretIsNeverPrinted(t *testing.T) {
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		if text := fmt.Sprintf(format, Credential{Secret: "hidden"}); strings.Contains(text, "hidden") {
			t.Error(format)
		}
	}
}
