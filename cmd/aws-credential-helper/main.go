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
	"strings"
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
	name := filepath.Base(os.Args[0])
	if err := run(context.Background(), name, os.Args[1:]); err != nil {
		report(name, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, name string, args []string) error {
	switch name {
	case "docker-credential-aws-credential-helper", "aws-credential-helper-ecr-docker":
		return answerDocker(ctx, args)
	case "aws-credential-helper-codeartifact-pnpm":
		return answerPnpm(ctx)
	case "aws-credential-helper-codeartifact-uv", "keyring":
		return answerUv(ctx, args)
	case "aws-credential-helper-eks-kubectl":
		return answerKubectl(ctx, args)
	case "aws-credential-helper-codecommit-git":
		return answerGit(ctx, args)
	}
	return runCommand(ctx, args)
}

func report(name string, err error) {
	if errors.Is(err, docker.ErrNotFound) {
		fmt.Println(err)
		return
	}
	out := os.Stderr
	// Docker shows a failed helper's stdout, not its stderr.
	if strings.HasSuffix(name, "-ecr-docker") || strings.HasPrefix(name, "docker-credential-") {
		out = os.Stdout
	}
	_, _ = fmt.Fprintln(out, "aws-credential-helper:", err)
}

func first(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

// loadForGet leaves the settings out of the other actions, which have to work without the file.
func loadForGet(args []string) (settings.Settings, error) {
	if first(args) != "get" {
		return settings.Settings{}, nil
	}
	return settings.Load()
}

func answerDocker(ctx context.Context, args []string) error {
	loaded, err := loadForGet(args)
	if err != nil {
		return err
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
	loaded, err := loadForGet(args)
	if err != nil {
		return err
	}
	return git.Answer(ctx, first(args), os.Stdin, os.Stdout, loaded.CodeCommit, aws.New())
}
