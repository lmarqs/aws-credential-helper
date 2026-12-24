package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const example = `ecr:
  - registry: 123456789012.dkr.ecr.us-east-1.amazonaws.com
    profile: my-profile
codeartifact:
  - registry: https://example-123456789012.d.codeartifact.us-east-1.amazonaws.com/npm/private/
    profile: my-profile
    # scopes: ["@example"]
  - registry: https://example-123456789012.d.codeartifact.us-east-1.amazonaws.com/pypi/private/
    profile: my-profile
eks:
  - cluster: example-dev
    region: us-east-1
    profile: my-profile
codecommit:
  - registry: https://git-codecommit.us-east-1.amazonaws.com
    profile: my-profile
`

func load(t *testing.T, text string) (Settings, string, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AWS_CREDENTIAL_HELPER_CONFIG", path)
	loaded, err := Load()
	return loaded, path, err
}

func TestLoad(t *testing.T) {
	got, _, err := load(t, example)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ECR) != 1 || len(got.NPM) != 1 || len(got.PyPI) != 1 || len(got.EKS) != 1 || len(got.CodeCommit) != 1 {
		t.Fatalf("got %+v", got)
	}
	for _, profile := range []string{got.ECR[0].Profile, got.NPM[0].Profile, got.PyPI[0].Profile, got.EKS[0].Profile, got.CodeCommit[0].Profile} {
		if profile != "my-profile" {
			t.Errorf("got profile %q", profile)
		}
	}
	if len(got.NPM[0].Scopes) != 0 {
		t.Errorf("got scopes %v", got.NPM[0].Scopes)
	}
}

func TestScopes(t *testing.T) {
	got, _, err := load(t, strings.Replace(example, "# scopes", "scopes", 1))
	if err != nil || len(got.NPM[0].Scopes) != 1 || got.NPM[0].Scopes[0] != "@example" {
		t.Errorf("got %+v, %v", got.NPM, err)
	}
}

func TestProfileAndSectionsAreOptional(t *testing.T) {
	got, _, err := load(t, "ecr:\n  - registry: 123456789012.dkr.ecr.us-east-1.amazonaws.com\neks:\n")
	if err != nil || len(got.ECR) != 1 || got.ECR[0].Profile != "" || len(got.NPM)+len(got.PyPI)+len(got.EKS)+len(got.CodeCommit) != 0 {
		t.Errorf("got %+v, %v", got, err)
	}
	if _, _, err := load(t, "# nothing yet\n"); err != nil {
		t.Errorf("empty settings: %v", err)
	}
}

func TestMistakes(t *testing.T) {
	for name, test := range map[string]struct{ text, message string }{
		"misspelled key":                          {"ecr:\n  - registry: 123456789012.dkr.ecr.us-east-1.amazonaws.com\n    profil: x\n", "profil"},
		"same cluster name twice":                 {"eks:\n  - {cluster: example-dev, region: us-east-1}\n  - {cluster: example-dev, region: us-east-2}\n", "example-dev"},
		"incomplete cluster":                      {"eks:\n  - cluster: example-dev\n", "region"},
		"CodeArtifact format":                     {"codeartifact:\n  - registry: https://example-123456789012.d.codeartifact.us-east-1.amazonaws.com/maven/private/\n", "/npm/ or /pypi/"},
		"one host with two profiles":              {"ecr:\n  - registry: 123456789012.dkr.ecr.us-east-1.amazonaws.com\n    profile: a\n  - registry: 123456789012.dkr.ecr.us-east-1.amazonaws.com\n", "two profiles"},
		"one CodeArtifact host with two profiles": {"codeartifact:\n  - {profile: a, registry: https://example-123456789012.d.codeartifact.us-east-1.amazonaws.com/pypi/a/}\n  - {profile: b, registry: https://example-123456789012.d.codeartifact.us-east-1.amazonaws.com/pypi/b/}\n", "two profiles"},
		"no https":                                {"codeartifact:\n  - registry: http://example-123456789012.d.codeartifact.us-east-1.amazonaws.com/npm/private/\n", "https://"},
		"scope":                                   {"codeartifact:\n  - registry: https://example-123456789012.d.codeartifact.us-east-1.amazonaws.com/npm/private/\n    scopes: [example]\n", "@"},
		"second document":                         {"ecr:\n---\necr:\n", "more than one document"},
		"not ECR":                                 {"ecr:\n  - registry: ghcr.io\n", "ghcr.io is not an ECR registry"},
	} {
		t.Run(name, func(t *testing.T) {
			_, path, err := load(t, test.text)
			if err == nil || !strings.Contains(err.Error(), test.message) || !strings.Contains(err.Error(), path) {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "none.yaml")
	t.Setenv("AWS_CREDENTIAL_HELPER_CONFIG", path)
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), path) {
		t.Errorf("got %v", err)
	}
}

func TestPath(t *testing.T) {
	t.Setenv("AWS_CREDENTIAL_HELPER_CONFIG", "")
	t.Setenv("HOME", "/h")
	for folder, want := range map[string]string{"/x": "/x", "": "/h/.config"} {
		t.Setenv("XDG_CONFIG_HOME", folder)
		if got, err := Path(); err != nil || got != want+"/aws-credential-helper/config.yaml" {
			t.Errorf("got %s, %v", got, err)
		}
	}
}
