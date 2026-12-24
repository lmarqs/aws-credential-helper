package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/codeartifact"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
)

func (Source) CodeArtifact(ctx context.Context, packages credential.Packages) (credential.Credential, error) {
	login := login{packages.Host, packages.Region, packages.Profile}
	config, err := login.config(ctx)
	if err != nil {
		return credential.Credential{}, err
	}
	reply, err := codeartifact.NewFromConfig(config).GetAuthorizationToken(ctx, &codeartifact.GetAuthorizationTokenInput{
		Domain:      aws.String(packages.Domain),
		DomainOwner: aws.String(packages.Account),
		// Zero ends the token with the AWS session. The default would let it outlive the session.
		DurationSeconds: aws.Int64(0),
	})
	if err != nil {
		return credential.Credential{}, login.failed(err)
	}
	return credential.Credential{Username: "aws", Secret: credential.Secret(aws.ToString(reply.AuthorizationToken))}, nil
}
