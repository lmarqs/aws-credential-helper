// Package aws gets passwords from AWS, with whatever login the SDK finds.
package aws

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
)

type Source struct{ Now func() time.Time }

func New() Source { return Source{Now: time.Now} }

// login is where a password comes from, and the name to show when that fails.
type login struct{ name, region, profile string }

func (l login) config(ctx context.Context) (aws.Config, error) {
	options := []func(*config.LoadOptions) error{config.WithRegion(l.region)}
	// A profile from the settings wins over the shell. Without one, the SDK looks in its usual places.
	if l.profile != "" {
		options = append(options, config.WithSharedConfigProfile(l.profile))
	}
	loaded, err := config.LoadDefaultConfig(ctx, options...)
	if err != nil {
		return aws.Config{}, l.failed(err)
	}
	return loaded, nil
}

func (l login) failed(err error) error {
	used := "the AWS login of this shell"
	if l.profile != "" {
		used = "profile " + l.profile
	}
	return fmt.Errorf("no access to %s with %s: %w", l.name, used, err)
}
