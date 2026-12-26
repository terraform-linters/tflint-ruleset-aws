package main

import (
	"slices"
	"strings"

	tfjson "github.com/hashicorp/terraform-json"
	"github.com/terraform-linters/tflint-ruleset-aws/rules/genutils"
)

type writeOnlyArgument struct {
	OriginalAttribute         string
	WriteOnlyAlternative      string
	WriteOnlyVersionAttribute string
}

func main() {
	genutils.Main(genutils.Files(generate))
}

func generate(provider *tfjson.ProviderSchema) ([]genutils.File, error) {
	resourcesWithWriteOnly := map[string][]writeOnlyArgument{}
	for resourceName, resource := range provider.ResourceSchemas {
		if arguments := writeOnlyArguments(resource); len(arguments) > 0 {
			// gather sensitive attributes with write only argument alternatives
			resourcesWithWriteOnly[resourceName] = findReplaceableAttribute(arguments, resource)
		}
	}

	ephemeralResourcesAsDataAlternative := []string{}
	for resourceName := range provider.EphemeralResourceSchemas {
		if provider.DataSourceSchemas[resourceName] != nil {
			ephemeralResourcesAsDataAlternative = append(ephemeralResourcesAsDataAlternative, resourceName)
		}
	}
	slices.Sort(ephemeralResourcesAsDataAlternative)

	return []genutils.File{
		{Name: "write_only_arguments_gen.go", Template: "write_only_arguments_gen.go.tmpl", Data: resourcesWithWriteOnly},
		{Name: "ephemeral_resources_gen.go", Template: "ephemeral_resources_gen.go.tmpl", Data: ephemeralResourcesAsDataAlternative},
	}, nil
}

func findReplaceableAttribute(arguments []string, resource *tfjson.Schema) []writeOnlyArgument {
	writeOnlyArguments := []writeOnlyArgument{}

	for _, argument := range arguments {
		// Check if the argument ends with "_wo" and if the original attribute without "_wo" suffix exists in the resource schema
		attribute := strings.TrimSuffix(argument, "_wo")
		versionAttribute := attribute + "_wo_version"
		if strings.HasSuffix(argument, "_wo") && resource.Block.Attributes[attribute] != nil {
			writeOnlyArgument := writeOnlyArgument{
				OriginalAttribute:    attribute,
				WriteOnlyAlternative: argument,
			}
			if resource.Block.Attributes[versionAttribute] != nil {
				writeOnlyArgument.WriteOnlyVersionAttribute = versionAttribute
			}
			writeOnlyArguments = append(writeOnlyArguments, writeOnlyArgument)
		}
	}

	return writeOnlyArguments
}

func writeOnlyArguments(resource *tfjson.Schema) []string {
	if resource == nil || resource.Block == nil {
		return []string{}
	}

	writeOnlyArguments := []string{}

	// Check if the resource has any write-only attributes
	for name, attribute := range resource.Block.Attributes {
		if attribute.WriteOnly {
			writeOnlyArguments = append(writeOnlyArguments, name)
		}
	}

	slices.Sort(writeOnlyArguments)

	return writeOnlyArguments
}
