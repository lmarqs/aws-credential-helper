package aws

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
	"github.com/lmarqs/aws-credential-helper/internal/fakeaws"
)

const profiles = `[profile from-settings]
aws_access_key_id=SETTINGS
aws_secret_access_key=x
[profile from-shell]
aws_access_key_id=SHELLPROFILE
aws_secret_access_key=x
`

// useFakeAWS leaves the login to the test.
func useFakeAWS(t *testing.T) {
	t.Helper()
	for _, variable := range os.Environ() {
		if name, _, _ := strings.Cut(variable, "="); strings.HasPrefix(name, "AWS_") {
			t.Setenv(name, "") // Restores it after the test.
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	file := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(file, []byte(profiles), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AWS_CONFIG_FILE", file)
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", file+"-none")
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	t.Setenv("AWS_ENDPOINT_URL", fakeaws.New(t))
}

func useKeys(t *testing.T, key string) {
	t.Helper()
	t.Setenv("AWS_ACCESS_KEY_ID", key)
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
}

func registry(profile string) credential.Registry {
	return credential.Registry{Host: "ecr.example", Region: "eu-west-1", Profile: profile}
}

func TestLogin(t *testing.T) {
	for name, test := range map[string]struct{ profile, keys, shellProfile, secret string }{
		"settings":                {"from-settings", "", "", "SETTINGS:eu-west-1"},
		"settings-win-over-shell": {"from-settings", "SHELLKEYS", "", "SETTINGS:eu-west-1"},
		"shell-variables":         {"", "SHELLKEYS", "", "SHELLKEYS:eu-west-1"},
		"shell-profile":           {"", "", "from-shell", "SHELLPROFILE:eu-west-1"},
	} {
		t.Run(name, func(t *testing.T) {
			useFakeAWS(t)
			if test.keys != "" {
				useKeys(t, test.keys)
			}
			if test.shellProfile != "" {
				t.Setenv("AWS_PROFILE", test.shellProfile)
			}
			got, err := New().ECR(t.Context(), registry(test.profile))
			if err != nil || got.Username != "AWS" || string(got.Secret) != test.secret {
				t.Errorf("got %s %s, %v", got.Username, string(got.Secret), err)
			}
		})
	}
}

func TestFailedLogin(t *testing.T) {
	const shell = "no access to ecr.example with the AWS login of this shell: "
	for name, test := range map[string]struct{ profile, keys, message string }{
		"no login":        {"", "", shell},
		"denied":          {"", "DENIED", shell},
		"missing profile": {"nope", "", "no access to ecr.example with profile nope: "},
	} {
		t.Run(name, func(t *testing.T) {
			useFakeAWS(t)
			if test.keys != "" {
				useKeys(t, test.keys)
			}
			if _, err := New().ECR(t.Context(), registry(test.profile)); err == nil || !strings.HasPrefix(err.Error(), test.message) {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestCodeArtifact(t *testing.T) {
	useFakeAWS(t)
	useKeys(t, "SHELLKEYS")
	packages := credential.Packages{Host: "h", Domain: "example", Account: "123456789012", Region: "us-east-1"}
	got, err := New().CodeArtifact(t.Context(), packages)
	if err != nil || got.Username != "aws" || string(got.Secret) != "SHELLKEYS:us-east-1:example:123456789012:0" {
		t.Errorf("got %s %s, %v", got.Username, string(got.Secret), err)
	}
}

func TestDescribeCluster(t *testing.T) {
	useFakeAWS(t)
	useKeys(t, "SHELLKEYS")
	got, err := New().DescribeCluster(t.Context(), credential.Cluster{Name: "example-dev", Region: "us-east-1"})
	want := credential.ClusterAddress{
		ARN:      "arn:aws:eks:us-east-1:123456789012:cluster/example-dev",
		Endpoint: "https://example-dev.example", Certificate: "Q0E=",
	}
	if err != nil || got != want {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestEKS(t *testing.T) {
	useFakeAWS(t)
	useKeys(t, "SHELLKEYS")
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	got, err := Source{Now: func() time.Time { return now }}.EKS(t.Context(), credential.Cluster{Name: "example-dev", Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	encoded, ok := strings.CutPrefix(string(got.Secret), "k8s-aws-v1.")
	link, err := base64.RawURLEncoding.DecodeString(encoded)
	if !ok || err != nil {
		t.Fatal(ok, err)
	}
	u, _ := url.Parse(string(link))
	q := u.Query()
	if u.Host != "sts.us-east-1.amazonaws.com" || q.Get("Action") != "GetCallerIdentity" ||
		q.Get("X-Amz-Expires") != "60" || q.Get("X-Amz-SignedHeaders") != "host;x-k8s-aws-id" {
		t.Error(u)
	}
	// Signs the link again, to know that it names this cluster.
	const emptyBodyHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	signed := q.Get("X-Amz-Signature")
	q.Del("X-Amz-Signature")
	stamp := q.Get("X-Amz-Date")
	request := "GET\n/\n" + strings.ReplaceAll(q.Encode(), "+", "%20") + "\nhost:" + u.Host + "\nx-k8s-aws-id:example-dev\n\nhost;x-k8s-aws-id\n" +
		emptyBodyHash
	sum := sha256.Sum256([]byte(request))
	key := []byte("AWS4secret")
	for _, part := range []string{stamp[:8], "us-east-1", "sts", "aws4_request"} {
		key = mac(key, part)
	}
	text := "AWS4-HMAC-SHA256\n" + stamp + "\n" + stamp[:8] + "/us-east-1/sts/aws4_request\n" + hex.EncodeToString(sum[:])
	if want := hex.EncodeToString(mac(key, text)); signed != want {
		t.Errorf("got signature %s, want %s", signed, want)
	}
	if !got.Expires.Equal(now.Add(14 * time.Minute)) {
		t.Error(got.Expires)
	}
}

// The expected value comes from botocore, for the same key, path and time.
func TestCodeCommit(t *testing.T) {
	useFakeAWS(t)
	useKeys(t, "AK")
	t.Setenv("AWS_SESSION_TOKEN", "TOKEN")
	source := Source{Now: func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }}
	registry := credential.Registry{Host: "git-codecommit.us-east-1.amazonaws.com", Region: "us-east-1"}
	got, err := source.CodeCommit(t.Context(), registry, "v1/repos/example")
	const secret = "20260102T030405Z2856da9f86240e4867fdc71278d84b2803f8f9d23aad15132f71086dba83b6bb"
	if err != nil || got.Username != "AK%TOKEN" || string(got.Secret) != secret {
		t.Error(got.Username, string(got.Secret), err)
	}
}

func TestEveryPasswordUsesTheProfile(t *testing.T) {
	useFakeAWS(t)
	useKeys(t, "SHELLKEYS")
	source, ctx, profile := New(), t.Context(), "from-settings"
	packages, err := source.CodeArtifact(ctx, credential.Packages{Host: "h", Domain: "d", Account: "1", Region: "us-east-1", Profile: profile})
	if err != nil || !strings.HasPrefix(string(packages.Secret), "SETTINGS:") {
		t.Error("CodeArtifact", err)
	}
	git, err := source.CodeCommit(ctx, credential.Registry{Host: "h", Region: "us-east-1", Profile: profile}, "p")
	if err != nil || git.Username != "SETTINGS" {
		t.Error("CodeCommit", err)
	}
	cluster := credential.Cluster{Name: "c", Region: "us-east-1", Profile: profile}
	token, err := source.EKS(ctx, cluster)
	link, _ := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(string(token.Secret), "k8s-aws-v1."))
	if err != nil || !strings.Contains(string(link), "X-Amz-Credential=SETTINGS%2F") {
		t.Error("EKS", err)
	}
	cluster.Profile = "nope"
	if _, err := source.DescribeCluster(ctx, cluster); err == nil {
		t.Error("DescribeCluster ignored the profile")
	}
}
