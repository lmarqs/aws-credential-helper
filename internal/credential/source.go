package credential

import "context"

type ECR interface {
	ECR(ctx context.Context, registry Registry) (Credential, error)
}

type CodeArtifact interface {
	CodeArtifact(ctx context.Context, packages Packages) (Credential, error)
}

type EKS interface {
	EKS(ctx context.Context, cluster Cluster) (Credential, error)
}

type Clusters interface {
	DescribeCluster(ctx context.Context, cluster Cluster) (ClusterAddress, error)
}

type CodeCommit interface {
	CodeCommit(ctx context.Context, registry Registry, path string) (Credential, error)
}
