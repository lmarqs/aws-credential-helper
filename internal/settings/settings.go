// Package settings reads config.yaml.
package settings

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
)

type Settings struct {
	ECR        []credential.Registry
	NPM, PyPI  []credential.Packages
	EKS        []credential.Cluster
	CodeCommit []credential.Registry
}

type registry struct {
	Registry string
	Profile  string
}

type content struct {
	ECR          []registry
	CodeArtifact []struct {
		Registry string
		Profile  string
		Scopes   []string
	}
	EKS []struct {
		Cluster string
		Region  string
		Profile string
	}
	CodeCommit []registry
}

func Path() (string, error) {
	if chosen := os.Getenv("AWS_CREDENTIAL_HELPER_CONFIG"); chosen != "" {
		return chosen, nil
	}
	folder := os.Getenv("XDG_CONFIG_HOME")
	if folder == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		folder = filepath.Join(home, ".config")
	}
	return filepath.Join(folder, "aws-credential-helper", "config.yaml"), nil
}

func Load() (Settings, error) {
	path, err := Path()
	if err != nil {
		return Settings{}, err
	}
	loaded, err := read(path)
	if err != nil {
		return Settings{}, fmt.Errorf("could not read %s: %w", path, err)
	}
	return loaded, nil
}

func read(path string) (Settings, error) {
	file, err := os.Open(path)
	if err != nil {
		// The path is already in the message of Load.
		if pathError, ok := errors.AsType[*os.PathError](err); ok {
			err = pathError.Err
		}
		return Settings{}, err
	}
	defer func() { _ = file.Close() }()

	var found content
	decoder := yaml.NewDecoder(file)
	// A misspelled "profile" would otherwise use another login without a word.
	decoder.KnownFields(true)
	if err := decoder.Decode(&found); err != nil && !errors.Is(err, io.EOF) {
		return Settings{}, err
	}
	if err := decoder.Decode(new(yaml.Node)); !errors.Is(err, io.EOF) {
		return Settings{}, errors.New("it has more than one document")
	}
	return found.settings()
}

func (c content) settings() (Settings, error) {
	ecr, ecrErr := registries(c.ECR, credential.NewECR)
	codeCommit, codeCommitErr := registries(c.CodeCommit, credential.NewCodeCommit)
	npm, pypi, packagesErr := c.packages()
	eks, eksErr := c.clusters()
	if err := errors.Join(ecrErr, codeCommitErr, packagesErr, eksErr,
		oneProfile(ecr), oneProfile(codeCommit), oneProfile(npm), oneProfile(pypi)); err != nil {
		return Settings{}, err
	}
	return Settings{ECR: ecr, NPM: npm, PyPI: pypi, EKS: eks, CodeCommit: codeCommit}, nil
}

func (c content) packages() (npm, pypi []credential.Packages, err error) {
	for _, entry := range c.CodeArtifact {
		packages, err := credential.NewPackages(entry.Registry, entry.Scopes, entry.Profile)
		if err != nil {
			return nil, nil, err
		}
		switch {
		case strings.Contains(packages.URL, "/npm/"):
			npm = append(npm, packages)
		case strings.Contains(packages.URL, "/pypi/"):
			pypi = append(pypi, packages)
		default:
			return nil, nil, fmt.Errorf("%s needs /npm/ or /pypi/", entry.Registry)
		}
	}
	return npm, pypi, nil
}

func (c content) clusters() ([]credential.Cluster, error) {
	var clusters []credential.Cluster
	seen := map[string]bool{}
	for _, entry := range c.EKS {
		if entry.Cluster == "" || entry.Region == "" {
			return nil, errors.New("each eks entry needs a cluster and a region")
		}
		if seen[entry.Cluster] {
			return nil, fmt.Errorf("cluster %s is there twice, and its name has to be unique", entry.Cluster)
		}
		seen[entry.Cluster] = true
		clusters = append(clusters, credential.Cluster{Name: entry.Cluster, Region: entry.Region, Profile: entry.Profile})
	}
	return clusters, nil
}

// oneProfile checks that a host leads to one login, because a tool can ask with only the host.
func oneProfile[E interface {
	HostName() string
	ProfileName() string
}](entries []E) error {
	profiles := map[string]string{}
	for _, entry := range entries {
		host, profile := entry.HostName(), entry.ProfileName()
		if other, found := profiles[host]; found && other != profile {
			return fmt.Errorf("%s has two profiles, and can have only one", host)
		}
		profiles[host] = profile
	}
	return nil
}

func registries(entries []registry, build func(address, profile string) (credential.Registry, error)) ([]credential.Registry, error) {
	var built []credential.Registry
	for _, entry := range entries {
		one, err := build(entry.Registry, entry.Profile)
		if err != nil {
			return nil, err
		}
		built = append(built, one)
	}
	return built, nil
}
