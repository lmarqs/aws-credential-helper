// Command aws-credential-helper gives tools the temporary AWS passwords they need. The name it was called with says
// which tool is asking.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lmarqs/aws-credential-helper/internal/aws"
	"github.com/lmarqs/aws-credential-helper/internal/settings"
	"github.com/lmarqs/aws-credential-helper/internal/tools/docker"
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
