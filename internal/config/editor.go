package config

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

var ErrEditorConflict = errors.New("configuration changed since it was read")

type Edit struct {
	Path  []string `json:"path"`
	Value any      `json:"value"`
}
type EditorDocument struct {
	Version  string         `json:"version"`
	YAML     string         `json:"yaml"`
	Config   map[string]any `json:"config"`
	Warnings []string       `json:"warnings"`
}

func editorVersion(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

func ReadEditor(path string) (EditorDocument, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return EditorDocument{}, err
	}
	return editorDocument(path, b)
}

func child(n *yaml.Node, key string) (*yaml.Node, bool) {
	if n.Kind != yaml.MappingNode {
		return nil, false
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1], true
		}
	}
	return nil, false
}

func setChild(n *yaml.Node, key string, val *yaml.Node) {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			old := n.Content[i+1]
			val.HeadComment, val.LineComment, val.FootComment = old.HeadComment, old.LineComment, old.FootComment
			n.Content[i+1] = val
			return
		}
	}
	n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, val)
}

func allowedEdit(p []string) bool {
	if len(p) == 1 && p[0] == "base_url" {
		return true
	}
	if len(p) == 2 && p[0] == "simulation" && slices.Contains([]string{"time_scale", "timezone"}, p[1]) {
		return true
	}
	if len(p) == 2 && p[0] == "population" && slices.Contains([]string{"size", "locale", "personas"}, p[1]) {
		return true
	}
	if (len(p) != 4 && len(p) != 5) || p[0] != "features" || p[2] != "actions" {
		return false
	}
	if len(p) == 5 && !slices.Contains([]string{"method", "path", "weight", "cooldown", "once", "auth"}, p[4]) {
		return false
	}
	return true
}

func applyEdit(root *yaml.Node, e Edit) error {
	if !allowedEdit(e.Path) {
		return fmt.Errorf("unsupported editor path %q", strings.Join(e.Path, "."))
	}
	n := root
	for _, key := range e.Path[:len(e.Path)-1] {
		next, ok := child(n, key)
		if n == root && key == "simulation" && (!ok || next.Tag == "!!null") {
			next = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
			setChild(n, key, next)
		}
		if next == nil || next.Kind != yaml.MappingNode {
			return errors.New("editor path does not exist or is not an inline mapping")
		}
		n = next
	}
	key := e.Path[len(e.Path)-1]
	val := new(yaml.Node)
	if err := val.Encode(e.Value); err != nil {
		return err
	}
	if len(e.Path) == 4 {
		if val.Kind != yaml.MappingNode {
			return errors.New("inline action must be a mapping")
		}
		if _, exists := child(n, key); exists {
			return errors.New("inline action already exists")
		}
	}
	setChild(n, key, val)
	return nil
}

func UpdateEditor(path, version string, changes []Edit, save bool) (EditorDocument, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return EditorDocument{}, err
	}
	if editorVersion(b) != version {
		return EditorDocument{}, ErrEditorConflict
	}
	var root yaml.Node
	if err = decode(b, &root); err != nil {
		return EditorDocument{}, fmt.Errorf("%s: %w", path, err)
	}
	root = *root.Content[0]
	for _, e := range changes {
		if err = applyEdit(&root, e); err != nil {
			return EditorDocument{}, err
		}
	}
	if len(changes) == 0 {
		return editorDocument(path, b)
	}
	var out strings.Builder
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	err = enc.Encode(&root)
	if closeErr := enc.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return EditorDocument{}, err
	}
	updated := []byte(out.String())
	doc, err := editorDocument(path, updated)
	if err != nil || !save {
		return doc, err
	}
	return doc, writeEditor(path, updated, b)
}

func editorDocument(path string, b []byte) (EditorDocument, error) {
	var cfg map[string]any
	if err := decode(b, &cfg); err != nil {
		return EditorDocument{}, err
	}
	c, err := loadBytes(path, b)
	if err != nil {
		return EditorDocument{}, err
	}
	return EditorDocument{editorVersion(b), string(b), cfg, c.Warnings}, nil
}

func writeEditor(path string, updated, original []byte) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("saving requires a regular configuration file")
	}
	current, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, original) {
		return ErrEditorConflict
	}
	if err := writeAtomic(path+".bak", original, 0600); err != nil {
		return err
	}
	return writeAtomic(path, updated, info.Mode().Perm())
}

func writeAtomic(path string, b []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-editor-*.yaml")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err = tmp.Chmod(mode); err == nil {
		_, err = tmp.Write(b)
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}
