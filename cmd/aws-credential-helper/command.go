package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/lmarqs/aws-credential-helper/internal/aws"
	"github.com/lmarqs/aws-credential-helper/internal/settings"
	"github.com/lmarqs/aws-credential-helper/internal/tools/docker"
	"github.com/lmarqs/aws-credential-helper/internal/tools/git"
	"github.com/lmarqs/aws-credential-helper/internal/tools/kubectl"
	"github.com/lmarqs/aws-credential-helper/internal/tools/pnpm"
	"github.com/lmarqs/aws-credential-helper/internal/tools/uv"
)

// version is set when a release is built.
var version = "dev"

const usage = `usage: aws-credential-helper link [tool...] [--dry-run]
       aws-credential-helper status [tool...]
       aws-credential-helper version

tools: docker, pnpm, uv, kubectl, git
       by default, those with a section in the settings, but link leaves kubectl out`

type tool struct {
	name       string
	configured bool
	// onlyByName keeps a tool out of a plain "link", because its login can often change a cluster.
	onlyByName bool
	isLinked   func() (bool, error)
	link       func(dryRun bool) error
}

func tools(ctx context.Context, s settings.Settings) []tool {
	return []tool{
		{"docker", len(s.ECR) > 0, false,
			func() (bool, error) { return docker.IsLinked(s.ECR) },
			func(dryRun bool) error { return docker.Link(os.Stdout, s.ECR, dryRun) }},
		{"pnpm", len(s.NPM) > 0, false,
			func() (bool, error) { return pnpm.IsLinked(s.NPM) },
			func(dryRun bool) error { return pnpm.Link(os.Stdout, s.NPM, dryRun) }},
		{"uv", len(s.PyPI) > 0, false,
			func() (bool, error) { return uv.IsLinked(s.PyPI) },
			func(dryRun bool) error { return uv.Link(os.Stdout, s.PyPI, dryRun) }},
		{"kubectl", len(s.EKS) > 0, true,
			func() (bool, error) { return kubectl.IsLinked(s.EKS) },
			func(dryRun bool) error { return kubectl.Link(ctx, os.Stdout, s.EKS, aws.New(), dryRun) }},
		{"git", len(s.CodeCommit) > 0, false,
			func() (bool, error) { return git.IsLinked(s.CodeCommit) },
			func(dryRun bool) error { return git.Link(os.Stdout, s.CodeCommit, dryRun) }},
	}
}

func runCommand(ctx context.Context, args []string) error {
	command := first(args)
	switch command {
	case "-h", "--help":
		fmt.Println(usage)
		return nil
	case "version":
		fmt.Println("aws-credential-helper", version)
		return nil
	case "link", "status":
	default:
		return errors.New(usage)
	}
	names, dryRun, err := parse(command, args[1:])
	if err != nil {
		return err
	}
	loaded, err := settings.Load()
	if err != nil {
		return err
	}
	chosen, err := choose(tools(ctx, loaded), names)
	if err != nil {
		return err
	}
	if command == "status" {
		return status(chosen)
	}
	return link(chosen, len(names) > 0, dryRun)
}

// parse reads the options by hand, because the flag package stops at the first tool.
func parse(command string, args []string) (names []string, dryRun bool, err error) {
	for _, arg := range args {
		switch {
		case arg == "--dry-run" && command == "link":
			dryRun = true
		case strings.HasPrefix(arg, "-"):
			return nil, false, fmt.Errorf("unknown option: %s", arg)
		default:
			names = append(names, arg)
		}
	}
	return names, dryRun, nil
}

func choose(all []tool, names []string) ([]tool, error) {
	path, err := settings.Path()
	if err != nil {
		return nil, err
	}
	if len(names) > 0 {
		return chooseNamed(all, names, path)
	}
	chosen := slices.DeleteFunc(all, func(t tool) bool { return !t.configured })
	if len(chosen) == 0 {
		return nil, fmt.Errorf("nothing configured in %s", path)
	}
	return chosen, nil
}

func chooseNamed(all []tool, names []string, path string) ([]tool, error) {
	var chosen []tool
	for _, name := range names {
		index := slices.IndexFunc(all, func(t tool) bool { return t.name == name })
		if index < 0 {
			return nil, fmt.Errorf("unknown tool: %s", name)
		}
		if !all[index].configured {
			return nil, fmt.Errorf("nothing for %s in %s", name, path)
		}
		chosen = append(chosen, all[index])
	}
	return chosen, nil
}

func status(chosen []tool) error {
	var mistakes error
	for _, t := range chosen {
		linked, err := t.isLinked()
		if err != nil {
			mistakes = errors.Join(mistakes, fmt.Errorf("%s: %w", t.name, err))
			continue
		}
		state := "unlinked"
		if linked {
			state = "linked"
		}
		fmt.Printf("%-9s %s\n", t.name, state)
	}
	return mistakes
}

func link(chosen []tool, named, dryRun bool) error {
	for _, t := range chosen {
		if t.onlyByName && !named {
			fmt.Printf("%[1]s: left out, to include it run: aws-credential-helper link %[1]s\n", t.name)
			continue
		}
		if err := t.link(dryRun); err != nil {
			return err
		}
	}
	return nil
}
