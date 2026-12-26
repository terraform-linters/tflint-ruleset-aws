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
	"regexp"
	"slices"
	"strings"
	"text/template"

	tfjson "github.com/hashicorp/terraform-json"
)

var heading = regexp.MustCompile("(^[A-Za-z])|_([A-Za-z])")

// ToCamel converts a string to CamelCase
func ToCamel(str string) string {
	exceptions := map[string]string{
		"ami":         "AMI",
		"db":          "DB",
		"alb":         "ALB",
		"elb":         "ELB",
		"elasticache": "ElastiCache",
		"iam":         "IAM",
		"ip":          "IP",
		"sql":         "SQL",
		"vm":          "VM",
		"os":          "OS",
		"id":          "ID",
		"tls":         "TLS",
		"oauth":       "OAuth",
		"ttl":         "TTL",
		"api":         "API",
		"uri":         "URI",
		"url":         "URL",
		"http":        "HTTP",
		"ui":          "UI",
		"dns":         "DNS",
		"ssh":         "SSH",
		"acl":         "ACL",
		"xss":         "XSS",
		"docdb":       "DocDB",
		"dynamodb":    "DynamoDB",
		"memorydb":    "MemoryDB",
	}
	parts := strings.Split(str, "_")
	replaced := make([]string, len(parts))
	for i, s := range parts {
		conv, ok := exceptions[s]
		if ok {
			replaced[i] = conv
		} else {
			replaced[i] = s
		}
	}
	str = strings.Join(replaced, "_")

	return heading.ReplaceAllStringFunc(str, func(s string) string {
		return strings.ToUpper(strings.Replace(s, "_", "", -1))
	})
}

// Main is the main function of a generator. It prints an error and exits.
func Main(generate func() error) {
	if err := generate(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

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
