package genutils

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"text/template"

	tfjson "github.com/hashicorp/terraform-json"
)

// File is a file that a generator renders from a template.
type File struct {
	Name     string
	Template string
	Data     any
}

// Files returns a generator that renders files from the provider schema. It
// also removes the generated Go files in the working directory that are no
// longer among them.
func Files(generate func(provider *tfjson.ProviderSchema) ([]File, error)) func() error {
	return func() error {
		provider, err := LoadProviderSchema("../../tools/provider-schema/schema.json")
		if err != nil {
			return err
		}
		files, err := generate(provider)
		if err != nil {
			return err
		}
		if err := WriteFiles(files); err != nil {
			return err
		}

		return removeStale(files)
	}
}

// WriteFiles writes the files, or none of them if any fails to render.
func WriteFiles(files []File) error {
	rendered := make([][]byte, len(files))
	for i, file := range files {
		src, err := file.render()
		if err != nil {
			return fmt.Errorf("rendering %s: %w", file.Name, err)
		}
		rendered[i] = src
	}

	for i, file := range files {
		if err := os.WriteFile(file.Name, rendered[i], 0644); err != nil {
			return err
		}
	}

	return nil
}

func (f File) render() ([]byte, error) {
	tmpl, err := template.ParseFiles(f.Template)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, f.Data); err != nil {
		return nil, err
	}
	if filepath.Ext(f.Name) != ".go" {
		return buf.Bytes(), nil
	}

	return format.Source(buf.Bytes())
}

// removeStale removes the .go files in the working directory that are not among
// the given ones. Only files containing "DO NOT EDIT" are considered generated.
func removeStale(files []File) error {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		return err
	}
	for _, path := range paths {
		if slices.ContainsFunc(files, func(f File) bool { return f.Name == path }) {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments|parser.PackageClauseOnly)
		if err != nil {
			return err
		}
		if !ast.IsGenerated(file) {
			continue
		}
		fmt.Printf("Removing stale file: %s\n", path)
		if err := os.Remove(path); err != nil {
			return err
		}
	}

	return nil
}
