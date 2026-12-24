package kubectl

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
	"github.com/lmarqs/aws-credential-helper/internal/files"
)

const helper = "aws-credential-helper-eks-kubectl"

func IsLinked(clusters []credential.Cluster) (bool, error) {
	_, _, config, err := read()
	if err != nil {
		return false, err
	}
	for _, cluster := range clusters {
		if !config.isLinked(cluster.Name) {
			return false, nil
		}
	}
	return true, nil
}

func Link(ctx context.Context, out io.Writer, clusters []credential.Cluster, source credential.Clusters, dryRun bool) error {
	if _, err := files.Program(helper); err != nil {
		return err
	}
	path, before, config, err := read()
	if err != nil {
		return err
	}
	after := before
	for _, cluster := range clusters {
		if config.isLinked(cluster.Name) {
			continue
		}
		if config.has("contexts", cluster.Name) || config.has("users", cluster.Name) {
			return fmt.Errorf("%s already has another context or user named %s", path, cluster.Name)
		}
		address, err := source.DescribeCluster(ctx, cluster)
		if err != nil {
			return err
		}
		if err := config.add(cluster.Name, address); err != nil {
			return err
		}
		if after, err = config.text(); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "kubectl: context %s\n", cluster.Name); err != nil {
			return err
		}
	}
	return files.Update(out, "kubectl", path, before, after, dryRun)
}

func read() (path, text string, config *kubeconfig, err error) {
	// KUBECONFIG can list several files, and kubectl writes to the first.
	for _, listed := range filepath.SplitList(os.Getenv("KUBECONFIG")) {
		if listed != "" {
			path = listed
			break
		}
	}
	if path == "" {
		folder, err := os.UserHomeDir()
		if err != nil {
			return "", "", nil, err
		}
		path = filepath.Join(folder, ".kube", "config")
	}
	if text, err = files.Read(path); err != nil {
		return "", "", nil, err
	}
	if config, err = parse(text); err != nil {
		return "", "", nil, fmt.Errorf("could not read %s: %w", path, err)
	}
	return path, text, config, nil
}
