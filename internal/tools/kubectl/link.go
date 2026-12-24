package kubectl

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
	"github.com/lmarqs/aws-credential-helper/internal/files"
)

const helper = "aws-credential-helper-eks-kubectl"

// file is one of the files that KUBECONFIG lists.
type file struct {
	path, text string
	config     *kubeconfig
}

func IsLinked(clusters []credential.Cluster) (bool, error) {
	listed, err := read()
	if err != nil {
		return false, err
	}
	return len(unlinked(listed, clusters)) == 0, nil
}

func Link(ctx context.Context, out io.Writer, clusters []credential.Cluster, source credential.Clusters, dryRun bool) error {
	if _, err := files.Program(helper); err != nil {
		return err
	}
	listed, err := read()
	if err != nil {
		return err
	}
	missing := unlinked(listed, clusters)
	for _, cluster := range missing {
		if err := conflict(listed, cluster); err != nil {
			return err
		}
	}
	first := listed[0] // Where kubectl writes too.
	after := first.text
	for _, cluster := range missing {
		address, err := source.DescribeCluster(ctx, cluster)
		if err != nil {
			return err
		}
		if err := first.config.add(cluster.Name, address); err != nil {
			return err
		}
		if after, err = first.config.text(); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "kubectl: context %s\n", cluster.Name); err != nil {
			return err
		}
	}
	return files.Update(out, "kubectl", first.path, first.text, after, dryRun)
}

func unlinked(listed []file, clusters []credential.Cluster) []credential.Cluster {
	var missing []credential.Cluster
	for _, cluster := range clusters {
		if !slices.ContainsFunc(listed, func(f file) bool { return f.config.isLinked(cluster) }) {
			missing = append(missing, cluster)
		}
	}
	return missing
}

func conflict(listed []file, cluster credential.Cluster) error {
	for _, f := range listed {
		if f.config.has("contexts", cluster.Name) || f.config.has("users", cluster.Name) {
			return fmt.Errorf("%s already has another context or user named %s", f.path, cluster.Name)
		}
	}
	return nil
}

func read() ([]file, error) {
	paths := slices.DeleteFunc(filepath.SplitList(os.Getenv("KUBECONFIG")), func(path string) bool { return path == "" })
	if len(paths) == 0 {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		paths = []string{filepath.Join(home, ".kube", "config")}
	}
	var listed []file
	for _, path := range paths {
		text, err := files.Read(path)
		if err != nil {
			return nil, err
		}
		config, err := parse(text)
		if err != nil {
			return nil, fmt.Errorf("could not read %s: %w", path, err)
		}
		listed = append(listed, file{path, text, config})
	}
	return listed, nil
}
