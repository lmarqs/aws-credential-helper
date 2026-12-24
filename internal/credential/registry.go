package credential

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// ErrNotConfigured means that an address is not in the settings, so it belongs to someone else.
var ErrNotConfigured = errors.New("not in the settings")

var (
	ecrHost          = regexp.MustCompile(`^\d{12}\.dkr\.ecr\.([a-z0-9-]+)\.amazonaws\.com$`)
	codeArtifactHost = regexp.MustCompile(`^(.+)-(\d{12})\.d\.codeartifact\.([a-z0-9-]+)\.amazonaws\.com$`)
	codeCommitHost   = regexp.MustCompile(`^git-codecommit(?:-fips)?\.([a-z0-9-]+)\.amazonaws\.com$`)
)

// Registry is an ECR registry or a CodeCommit endpoint.
type Registry struct{ Host, Region, Profile string }

// Packages is a CodeArtifact repository. Its URL ends in one slash.
type Packages struct {
	URL, Host, Domain, Account, Region, Profile string
	Scopes                                      []string
}

type Cluster struct{ Name, Region, Profile string }

type ClusterAddress struct{ ARN, Endpoint, Certificate string }

func NewECR(address, profile string) (Registry, error) {
	return newRegistry(ecrHost, "an ECR registry", address, profile)
}

func NewCodeCommit(address, profile string) (Registry, error) {
	return newRegistry(codeCommitHost, "a CodeCommit address", address, profile)
}

func newRegistry(pattern *regexp.Regexp, kind, address, profile string) (Registry, error) {
	parts, err := match(pattern, kind, address)
	if err != nil {
		return Registry{}, err
	}
	return Registry{Host: parts[0], Region: parts[1], Profile: profile}, nil
}

func NewPackages(url string, scopes []string, profile string) (Packages, error) {
	parts, err := match(codeArtifactHost, "a CodeArtifact registry", url)
	if err != nil {
		return Packages{}, err
	}
	if !strings.HasPrefix(url, "https://") {
		return Packages{}, fmt.Errorf("%s has to start with https://", url)
	}
	for _, scope := range scopes {
		if !strings.HasPrefix(scope, "@") {
			return Packages{}, fmt.Errorf("scope %s has to start with @", scope)
		}
	}
	return Packages{
		URL: strings.TrimRight(url, "/") + "/", Host: parts[0], Domain: parts[1], Account: parts[2], Region: parts[3],
		Profile: profile, Scopes: scopes,
	}, nil
}

func match(pattern *regexp.Regexp, kind, address string) ([]string, error) {
	parts := pattern.FindStringSubmatch(HostOf(address))
	if parts == nil {
		return nil, fmt.Errorf("%s is not %s", address, kind)
	}
	return parts, nil
}

// HostOf drops the scheme, user and path of a URL.
func HostOf(url string) string {
	host := strings.TrimSpace(url)
	if _, after, found := strings.Cut(host, "://"); found {
		host = after
	}
	host, _, _ = strings.Cut(host, "/")
	return host[strings.LastIndex(host, "@")+1:]
}

func (r Registry) HostName() string { return r.Host }
func (p Packages) HostName() string { return p.Host }

func (r Registry) ProfileName() string { return r.Profile }
func (p Packages) ProfileName() string { return p.Profile }

// Find returns the entry with the host of a URL.
func Find[E interface{ HostName() string }](entries []E, url string) (E, error) {
	host := HostOf(url)
	for _, entry := range entries {
		if entry.HostName() == host {
			return entry, nil
		}
	}
	var none E
	return none, fmt.Errorf("%s is %w", host, ErrNotConfigured)
}
