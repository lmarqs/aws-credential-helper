// Command aws-credential-helper gives tools the temporary AWS passwords they need. The name it was called with says
// which tool is asking.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/lmarqs/aws-credential-helper/internal/aws"
	"github.com/lmarqs/aws-credential-helper/internal/credential"
	"github.com/lmarqs/aws-credential-helper/internal/settings"
	"github.com/lmarqs/aws-credential-helper/internal/tools/docker"
	"github.com/lmarqs/aws-credential-helper/internal/tools/git"
	"github.com/lmarqs/aws-credential-helper/internal/tools/kubectl"
	"github.com/lmarqs/aws-credential-helper/internal/tools/pnpm"
	"github.com/lmarqs/aws-credential-helper/internal/tools/uv"
)

func main() {
	ctx, args := context.Background(), os.Args[1:]
	var err error
	switch filepath.Base(os.Args[0]) {
	case "docker-credential-aws-credential-helper", "aws-credential-helper-ecr-docker":
		if err = answerDocker(ctx, args); err != nil {
			// Docker shows a failed helper's stdout, not its stderr.
			if !errors.Is(err, docker.ErrNotFound) {
				err = fmt.Errorf("aws-credential-helper: %w", err)
			}
			fmt.Println(err)
			os.Exit(1)
		}
	case "aws-credential-helper-codeartifact-pnpm":
		err = answerPnpm(ctx)
	case "aws-credential-helper-codeartifact-uv", "keyring":
		err = answerUv(ctx, args)
	case "aws-credential-helper-eks-kubectl":
		err = answerKubectl(ctx, args)
	case "aws-credential-helper-codecommit-git":
		err = answerGit(ctx, args)
	default:
		err = runCommand(ctx, args)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "aws-credential-helper:", err)
		os.Exit(1)
	}
}

func first(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func answerDocker(ctx context.Context, args []string) error {
	var loaded settings.Settings
	if first(args) == "get" {
		var err error
		if loaded, err = settings.Load(); err != nil {
			return err
		}
	}
	return docker.Answer(ctx, first(args), os.Stdin, os.Stdout, loaded.ECR, aws.New())
}

func answerPnpm(ctx context.Context) error {
	loaded, err := settings.Load()
	if err != nil {
		return err
	}
	return pnpm.Answer(ctx, os.Stdout, loaded.NPM, aws.New())
}

func answerUv(ctx context.Context, args []string) error {
	var loaded settings.Settings
	var err error
	if uv.IsRequest(args) {
		loaded, err = settings.Load()
	}
	if err == nil {
		err = uv.Answer(ctx, args, os.Stdout, loaded.PyPI, aws.New())
	}
	// Without settings, no request is ours.
	if errors.Is(err, credential.ErrNotConfigured) || errors.Is(err, fs.ErrNotExist) {
		return otherKeyring(args, err)
	}
	return err
}

// otherKeyring hands the request over, or returns the reason for it when there is no other keyring.
func otherKeyring(args []string, reason error) error {
	// Two copies of this program would otherwise call each other forever.
	const called = "AWS_CREDENTIAL_HELPER_KEYRING"
	other := uv.OtherKeyring()
	if other == "" || os.Getenv(called) != "" {
		return reason
	}
	return syscall.Exec(other, append([]string{other}, args...), append(os.Environ(), called+"=1"))
}

func answerKubectl(ctx context.Context, args []string) error {
	loaded, err := settings.Load()
	if err != nil {
		return err
	}
	return kubectl.Answer(ctx, first(args), os.Stdout, loaded.EKS, aws.New())
}

func answerGit(ctx context.Context, args []string) error {
	var loaded settings.Settings
	if first(args) == "get" {
		var err error
		if loaded, err = settings.Load(); err != nil {
			return err
		}
	}
	return git.Answer(ctx, first(args), os.Stdin, os.Stdout, loaded.CodeCommit, aws.New())
}
