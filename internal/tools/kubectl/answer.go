// Package kubectl speaks to kubectl's exec plugins: https://kubernetes.io/docs/reference/access-authn-authz/authentication
package kubectl

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
)

const version = "client.authentication.k8s.io/v1beta1"

type execCredential struct {
	Kind       string   `json:"kind"`
	APIVersion string   `json:"apiVersion"`
	Spec       struct{} `json:"spec"`
	Status     status   `json:"status"`
}

type status struct {
	ExpirationTimestamp string `json:"expirationTimestamp"`
	Token               string `json:"token"`
}

func Answer(ctx context.Context, name string, out io.Writer, clusters []credential.Cluster, source credential.EKS) error {
	index := slices.IndexFunc(clusters, func(c credential.Cluster) bool { return c.Name == name })
	if index < 0 {
		return fmt.Errorf("no cluster '%s' under eks in the settings", name)
	}
	found, err := source.EKS(ctx, clusters[index])
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(execCredential{
		Kind: "ExecCredential", APIVersion: version,
		Status: status{found.Expires.UTC().Format(time.RFC3339), string(found.Secret)},
	})
}
