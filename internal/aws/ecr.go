package aws

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecr"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
)

func (Source) ECR(ctx context.Context, registry credential.Registry) (credential.Credential, error) {
	login := login{registry.Host, registry.Region, registry.Profile}
	config, err := login.config(ctx)
	if err != nil {
		return credential.Credential{}, err
	}
	reply, err := ecr.NewFromConfig(config).GetAuthorizationToken(ctx, &ecr.GetAuthorizationTokenInput{})
	if err != nil {
		return credential.Credential{}, login.failed(err)
	}
	if len(reply.AuthorizationData) == 0 {
		return credential.Credential{}, login.failed(errors.New("the reply has no password"))
	}
	token, err := base64.StdEncoding.DecodeString(aws.ToString(reply.AuthorizationData[0].AuthorizationToken))
	username, secret, found := strings.Cut(string(token), ":")
	if err != nil || !found {
		return credential.Credential{}, login.failed(errors.New("the reply has an unknown format"))
	}
	return credential.Credential{Username: username, Secret: credential.Secret(secret)}, nil
}
