package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

const (
	eksSettings   = "eks:\n  - {cluster: example-dev, region: us-east-1}\n  - {cluster: example-tools, region: us-east-2}\n"
	kubectlHelper = "aws-credential-helper-eks-kubectl"
)

type kubeconfig struct {
	Kind           string
	CurrentContext *string `yaml:"current-context"`
	Clusters       []struct {
		Name    string
		Cluster map[string]string
	}
	Contexts []struct {
		Name    string
		Context map[string]string
	}
	Users []struct {
		Name string
		User struct {
			Exec struct {
				Command string
				Args    []string
			}
		}
	}
}

func (h *home) kubeconfig(t *testing.T, name string) kubeconfig {
	t.Helper()
	var config kubeconfig
	if err := yaml.Unmarshal([]byte(h.read(t, name)), &config); err != nil {
		t.Fatal(err)
	}
	return config
}

func TestKubectlAnswer(t *testing.T) {
	h := newHome(t, eksSettings)
	got := h.run(t, "", nil, kubectlHelper, "example-dev")
	var reply struct {
		Kind, APIVersion string
		Status           struct{ Token, ExpirationTimestamp string }
	}
	if err := json.Unmarshal([]byte(got.stdout), &reply); err != nil {
		t.Fatal(got, err)
	}
	expires, err := time.Parse("2006-01-02T15:04:05Z", reply.Status.ExpirationTimestamp)
	if left := time.Until(expires); err != nil || left < 13*time.Minute || left > 14*time.Minute {
		t.Error(reply.Status.ExpirationTimestamp, err)
	}
	if reply.Kind != "ExecCredential" || reply.APIVersion != "client.authentication.k8s.io/v1beta1" || !strings.HasPrefix(reply.Status.Token, "k8s-aws-v1.") {
		t.Error(got.stdout)
	}
	if got := h.run(t, "", nil, kubectlHelper, "nope"); got.code != 1 || !strings.Contains(got.stderr, "nope") {
		t.Errorf("got %+v", got)
	}
}

func TestKubectlLinkNew(t *testing.T) {
	h := newHome(t, eksSettings)
	h.wantStatus(t, "kubectl   unlinked\n")
	h.link(t, "kubectl")
	got := h.kubeconfig(t, "kubeconfig")
	if got.Kind != "Config" || got.CurrentContext != nil || len(got.Clusters) != 2 || len(got.Contexts) != 2 || len(got.Users) != 2 {
		t.Fatal(h.read(t, "kubeconfig"))
	}
	const arn = "arn:aws:eks:us-east-2:123456789012:cluster/example-tools"
	cluster, context, user := got.Clusters[1], got.Contexts[1], got.Users[1]
	if cluster.Name != arn || cluster.Cluster["server"] != "https://example-tools.example" || cluster.Cluster["certificate-authority-data"] != "Q0E=" ||
		context.Name != "example-tools" || context.Context["cluster"] != arn || context.Context["user"] != "example-tools" ||
		user.Name != "example-tools" || user.User.Exec.Command != kubectlHelper || len(user.User.Exec.Args) != 1 || user.User.Exec.Args[0] != "example-tools" {
		t.Error(h.read(t, "kubeconfig"))
	}
	h.wantStatus(t, "kubectl   linked\n")
	before := h.read(t, "kubeconfig")
	h.link(t, "kubectl")
	if h.read(t, "kubeconfig") != before {
		t.Error("the second link wrote")
	}
}

func TestKubectlLinkKeepsTheRest(t *testing.T) {
	h := newHome(t, eksSettings)
	h.write(t, "kubeconfig", `# my file
apiVersion: v1
kind: Config
clusters: []
contexts:
- context: {cluster: mine, user: mine} # my cluster
  name: mine
current-context: mine
users: null
`)
	h.link(t, "kubectl")
	text, got := h.read(t, "kubeconfig"), h.kubeconfig(t, "kubeconfig")
	if !strings.HasPrefix(text, "# my file\n") || !strings.Contains(text, "# my cluster") || got.CurrentContext == nil || *got.CurrentContext != "mine" ||
		len(got.Contexts) != 3 || got.Contexts[0].Name != "mine" || len(got.Clusters) != 2 || len(got.Users) != 2 {
		t.Error(text)
	}
}

func TestKubectlLinkKeepsAFileWithOnlyComments(t *testing.T) {
	h := newHome(t, eksSettings)
	h.write(t, "kubeconfig", "# my notes")
	h.link(t, "kubectl")
	if text := h.read(t, "kubeconfig"); !strings.HasPrefix(text, "# my notes\n") || len(h.kubeconfig(t, "kubeconfig").Users) != 2 {
		t.Error(text)
	}
}

func TestKubectlLinkStops(t *testing.T) {
	h := newHome(t, eksSettings)
	for text, message := range map[string]string{
		"users:\n- name: example-dev\n  user: {token: hidden}\n": "already has another context or user named example-dev",
		"users: hidden\n":              "not a kubeconfig",
		"kind: Config\n---\na: hidden": "more than one document",
	} {
		h.write(t, "kubeconfig", text)
		h.wantStop(t, "kubectl", "kubeconfig", message)
	}
}

func TestKubectlLinkFirstFile(t *testing.T) {
	h := newHome(t, eksSettings)
	env := []string{"KUBECONFIG=:" + h.path("a") + ":" + h.path("b")}
	if got := h.run(t, "", env, program, "link", "kubectl"); got.code != 0 {
		t.Fatal(got)
	}
	if h.read(t, "a") == "" || h.read(t, "b") != "" {
		t.Error("wrote to the wrong file")
	}
}

func TestLinkEveryTool(t *testing.T) {
	h := newHome(t, ecrSettings+eksSettings)
	h.write(t, "kubeconfig", "current-context: mine\n")
	h.link(t)
	h.wantStatus(t, "docker    linked\nkubectl   linked\n")
	if current := h.kubeconfig(t, "kubeconfig").CurrentContext; current == nil || *current != "mine" {
		t.Error(h.read(t, "kubeconfig"))
	}
}
