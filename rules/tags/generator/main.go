//go:build generators

package main

import (
	"sort"

	tfjson "github.com/hashicorp/terraform-json"
	"github.com/terraform-linters/tflint-ruleset-aws/rules/genutils"
)

func main() {
	genutils.Main(genutils.Files(generate))
}

func generate(provider *tfjson.ProviderSchema) ([]genutils.File, error) {
	var resources []string
	for name, resource := range provider.ResourceSchemas {
		if _, ok := resource.Block.Attributes["tags"]; ok {
			resources = append(resources, name)
		}
	}
	sort.Strings(resources)

	return []genutils.File{
		{Name: "resources.go", Template: "resources.go.tmpl", Data: resources},
	}, nil
}
