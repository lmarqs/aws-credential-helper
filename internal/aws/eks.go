package aws

import (
	"context"
	"encoding/base64"
	"errors"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eks"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	smithyhttp "github.com/aws/smithy-go/transport/http"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
)

// tokenLifetime is one minute less than a cluster accepts, for a slow clock.
const tokenLifetime = 14 * time.Minute

// EKS returns a signed link to "who am I", which the cluster opens: https://github.com/kubernetes-sigs/aws-iam-authenticator
func (s Source) EKS(ctx context.Context, cluster credential.Cluster) (credential.Credential, error) {
	login := login{cluster.Name, cluster.Region, cluster.Profile}
	config, err := login.config(ctx)
	if err != nil {
		return credential.Credential{}, err
	}
	link, err := sts.NewPresignClient(sts.NewFromConfig(config)).PresignGetCallerIdentity(ctx, &sts.GetCallerIdentityInput{},
		func(presign *sts.PresignOptions) {
			presign.ClientOptions = append(presign.ClientOptions, func(options *sts.Options) {
				options.BaseEndpoint = aws.String("https://sts." + cluster.Region + ".amazonaws.com")
				options.APIOptions = append(options.APIOptions,
					smithyhttp.SetHeaderValue("x-k8s-aws-id", cluster.Name),
					smithyhttp.SetHeaderValue("X-Amz-Expires", "60"))
			})
		})
	if err != nil {
		return credential.Credential{}, login.failed(err)
	}
	return credential.Credential{
		Secret:  credential.Secret("k8s-aws-v1." + base64.RawURLEncoding.EncodeToString([]byte(link.URL))),
		Expires: s.Now().Add(tokenLifetime),
	}, nil
}

func (Source) DescribeCluster(ctx context.Context, cluster credential.Cluster) (credential.ClusterAddress, error) {
	login := login{cluster.Name, cluster.Region, cluster.Profile}
	config, err := login.config(ctx)
	if err != nil {
		return credential.ClusterAddress{}, err
	}
	reply, err := eks.NewFromConfig(config).DescribeCluster(ctx, &eks.DescribeClusterInput{Name: aws.String(cluster.Name)})
	if err != nil {
		return credential.ClusterAddress{}, login.failed(err)
	}
	found := reply.Cluster
	if found == nil || found.Endpoint == nil || found.CertificateAuthority == nil {
		return credential.ClusterAddress{}, login.failed(errors.New("the cluster has no address yet"))
	}
	return credential.ClusterAddress{
		ARN:         aws.ToString(found.Arn),
		Endpoint:    aws.ToString(found.Endpoint),
		Certificate: aws.ToString(found.CertificateAuthority.Data),
	}, nil
}
