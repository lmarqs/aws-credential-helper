package kubectl

import (
	"bytes"
	"errors"
	"io"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
)

// kubeconfig edits a tree, which keeps comments, order and unknown fields.
type kubeconfig struct {
	document *yaml.Node
	notes    string // The text of a file that has only comments, which the parser drops.
}

type plugin struct {
	APIVersion      string   `yaml:"apiVersion"`
	Command         string   `yaml:"command"`
	Args            []string `yaml:"args"`
	InteractiveMode string   `yaml:"interactiveMode"`
}

// The errors of the parser are left out, because they can quote the file.
var errFormat = errors.New("it is not a kubeconfig")

func parse(text string) (*kubeconfig, error) {
	decoder := yaml.NewDecoder(strings.NewReader(text))
	var document yaml.Node
	switch err := decoder.Decode(&document); {
	case errors.Is(err, io.EOF):
		return empty(text)
	case err != nil:
		return nil, errFormat
	}
	if err := decoder.Decode(new(yaml.Node)); !errors.Is(err, io.EOF) {
		return nil, errors.New("it has more than one document")
	}
	config := &kubeconfig{document: &document}
	if config.root().Kind != yaml.MappingNode {
		return nil, errFormat
	}
	for _, section := range []string{"clusters", "contexts", "users"} {
		list := value(config.root(), section)
		if list == nil || list.Tag == "!!null" {
			continue
		}
		if list.Kind != yaml.SequenceNode {
			return nil, errFormat
		}
	}
	return config, nil
}

func empty(notes string) (*kubeconfig, error) {
	if notes != "" && !strings.HasSuffix(notes, "\n") {
		notes += "\n"
	}
	root, err := node(struct {
		APIVersion string `yaml:"apiVersion"`
		Kind       string `yaml:"kind"`
	}{"v1", "Config"})
	if err != nil {
		return nil, err
	}
	return &kubeconfig{document: &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{root}}, notes: notes}, nil
}

func (k *kubeconfig) root() *yaml.Node { return k.document.Content[0] }

// find returns the entry of a section with a name, or nil.
func (k *kubeconfig) find(section, name string) *yaml.Node {
	list := value(k.root(), section)
	if list == nil {
		return nil
	}
	for _, entry := range list.Content {
		if found := value(entry, "name"); found != nil && found.Value == name {
			return entry
		}
	}
	return nil
}

func (k *kubeconfig) has(section, name string) bool { return k.find(section, name) != nil }

// isLinked checks the whole chain, so that a token never goes to a cluster other than the one in the settings.
func (k *kubeconfig) isLinked(cluster credential.Cluster) bool {
	context := value(k.find("contexts", cluster.Name), "context")
	arn := strings.Split(scalar(context, "cluster"), ":")
	exec := value(value(k.find("users", cluster.Name), "user"), "exec")
	args := value(exec, "args")
	return scalar(context, "user") == cluster.Name &&
		len(arn) == 6 && arn[2] == "eks" && arn[3] == cluster.Region && arn[5] == "cluster/"+cluster.Name &&
		scalar(exec, "command") == helper &&
		args != nil && len(args.Content) == 1 && args.Content[0].Value == cluster.Name
}

func (k *kubeconfig) add(name string, address credential.ClusterAddress) error {
	type fields = map[string]any
	entries := []struct {
		section string
		entry   any
	}{
		{"contexts", fields{"name": name, "context": fields{"cluster": address.ARN, "user": name}}},
		{"users", fields{"name": name, "user": fields{"exec": plugin{version, helper, []string{name}, "IfAvailable"}}}},
	}
	if !k.has("clusters", address.ARN) {
		details := fields{"server": address.Endpoint, "certificate-authority-data": address.Certificate}
		entries = append(entries, struct {
			section string
			entry   any
		}{"clusters", fields{"name": address.ARN, "cluster": details}})
	}
	for _, e := range entries {
		entry, err := node(e.entry)
		if err != nil {
			return err
		}
		k.append(e.section, entry)
	}
	return nil
}

func (k *kubeconfig) append(section string, entry *yaml.Node) {
	list := value(k.root(), section)
	if list == nil {
		list = &yaml.Node{Kind: yaml.SequenceNode}
		k.root().Content = append(k.root().Content, &yaml.Node{Kind: yaml.ScalarNode, Value: section}, list)
	}
	if len(list.Content) == 0 {
		// Turns null and [] into a list with one entry per line.
		list.Kind, list.Tag, list.Value, list.Style = yaml.SequenceNode, "!!seq", "", 0
	}
	list.Content = append(list.Content, entry)
}

func (k *kubeconfig) text() (string, error) {
	var text bytes.Buffer
	encoder := yaml.NewEncoder(&text)
	encoder.SetIndent(2)
	if err := errors.Join(encoder.Encode(k.document), encoder.Close()); err != nil {
		return "", err
	}
	return k.notes + text.String(), nil
}

func node(content any) (*yaml.Node, error) {
	var built yaml.Node
	return &built, built.Encode(content)
}

func scalar(mapping *yaml.Node, key string) string {
	if found := value(mapping, key); found != nil {
		return found.Value
	}
	return ""
}

// value returns the value of a key, or nil. A nil mapping has no keys.
func value(mapping *yaml.Node, key string) *yaml.Node {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}
