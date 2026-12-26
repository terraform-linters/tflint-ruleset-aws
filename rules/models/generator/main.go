//go:build generators

package main

import (
	"fmt"
	"sort"

	hcl "github.com/hashicorp/hcl/v2"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/terraform-linters/tflint-ruleset-aws/rules/genutils"
)

type mappingFile struct {
	Import   string    `hcl:"import"`
	Mappings []mapping `hcl:"mapping,block"`
	Tests    []test    `hcl:"test,block"`
}

type mapping struct {
	Resource string         `hcl:"resource,label"`
	Attrs    hcl.Attributes `hcl:",remain"`
}

type test struct {
	Resource  string `hcl:"resource,label"`
	Attribute string `hcl:"attribute,label"`
	OK        string `hcl:"ok"`
	NG        string `hcl:"ng"`
}

func main() {
	genutils.Main(genutils.Files(generate))
}

func generate(provider *tfjson.ProviderSchema) ([]genutils.File, error) {
	mappingFiles, err := genutils.ReadHCL[mappingFile]("./mappings/*.hcl")
	if err != nil {
		return nil, err
	}

	var files []genutils.File
	var generatedRules []string
	var patternRules []string
	var mapRules []*mapRuleMeta
	for _, mappingFile := range mappingFiles {
		api, err := genutils.ReadJSON[map[string]interface{}](mappingFile.Import)
		if err != nil {
			return nil, err
		}
		shapes, ok := api["shapes"].(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("%s has no valid \"shapes\" key", mappingFile.Import)
		}

		evalCtx := buildEvalContext(shapes)

		for _, mapping := range mappingFile.Mappings {
			for attribute, value := range mapping.Attrs {
				fmt.Printf("Checking `%s.%s`\n", mapping.Resource, attribute)

				// Evaluate the expression to see what type of mapping it is
				result, diags := value.Expr.Value(evalCtx)
				if diags.HasErrors() {
					return nil, fmt.Errorf("evaluating `%s.%s`: %w", mapping.Resource, attribute, diags)
				}

				// Check if result is a map (fully resolved constraints)
				if result.Type().Equals(mapResultType) {
					schema, err := lookupSchemaAttribute(mapping.Resource, attribute, provider)
					if err != nil {
						return nil, err
					}

					fmt.Printf("Generating map rule for `%s.%s`\n", mapping.Resource, attribute)
					if meta := buildMapRuleMetaFromShapes(mapping.Resource, attribute, result, schema); meta != nil {
						mapRules = append(mapRules, meta)
						generatedRules = append(generatedRules, meta.RuleName)
					}
					continue
				}

				// Result should be a shape object for simple mappings
				if !result.Type().Equals(shapeType) {
					return nil, fmt.Errorf("`%s.%s` evaluated to unexpected type %s",
						mapping.Resource, attribute, result.Type().FriendlyName())
				}

				shapeName := result.GetAttr("name").AsString()
				if shapeName == "any" {
					continue
				}

				model := shapeToModel(result)

				schema, err := fetchSchema(mapping.Resource, attribute, model, provider)
				if err != nil {
					return nil, err
				}
				if validMapping(model) {
					fmt.Printf("Generating rule for `%s.%s`\n", mapping.Resource, attribute)
					meta, err := buildRuleMeta(mapping.Resource, attribute, model, schema)
					if err != nil {
						return nil, fmt.Errorf("`%s.%s`: %w", mapping.Resource, attribute, err)
					}
					files = append(files, ruleFile(*meta))
					for _, test := range mappingFile.Tests {
						if mapping.Resource == test.Resource && attribute == test.Attribute {
							files = append(files, ruleTestFile(*meta, test))
						}
					}
					generatedRules = append(generatedRules, meta.RuleName)
					patternRules = append(patternRules, meta.RuleName)
				} else {
					// Try traversing to find map constraints (only works for Smithy map types)
					keyModel, valueModel := traverseToMapConstraints(shapes, shapeName)
					if keyModel != nil && valueModel != nil {
						if validMapping(keyModel) || validMapping(valueModel) {
							fmt.Printf("Generating map rule for `%s.%s`\n", mapping.Resource, attribute)
							if meta := buildMapRuleMeta(mapping.Resource, attribute, nil, keyModel, valueModel, schema); meta != nil {
								mapRules = append(mapRules, meta)
								generatedRules = append(generatedRules, meta.RuleName)
							}
						}
					}
				}
			}
		}
	}

	sort.Strings(generatedRules)
	sort.Strings(patternRules)

	return append(files,
		mapRulesFile(mapRules),
		providerFile(patternRules),
		docFile(generatedRules),
	), nil
}

func lookupSchemaAttribute(resource, attribute string, provider *tfjson.ProviderSchema) (*tfjson.SchemaAttribute, error) {
	resourceSchema, ok := provider.ResourceSchemas[resource]
	if !ok {
		return nil, fmt.Errorf("resource `%s` not found in the Terraform schema", resource)
	}
	attrSchema, ok := resourceSchema.Block.Attributes[attribute]
	if !ok {
		if _, ok := resourceSchema.Block.NestedBlocks[attribute]; !ok {
			return nil, fmt.Errorf("`%s.%s` not found in the Terraform schema", resource, attribute)
		}
	}
	return attrSchema, nil
}

func fetchSchema(resource, attribute string, model map[string]interface{}, provider *tfjson.ProviderSchema) (*tfjson.SchemaAttribute, error) {
	attrSchema, err := lookupSchemaAttribute(resource, attribute, provider)
	if err != nil {
		return nil, err
	}

	modelType, ok := model["type"].(string)
	if !ok {
		return nil, fmt.Errorf("`%s.%s` model has no type field", resource, attribute)
	}
	if modelType == "string" && attrSchema != nil {
		ty := attrSchema.AttributeType.FriendlyName()
		if ty != "string" && ty != "number" {
			return nil, fmt.Errorf("`%s.%s` is expected as string, but not (%s)", resource, attribute, ty)
		}
	}

	return attrSchema, nil
}

func validMapping(model map[string]interface{}) bool {
	modelType, ok := model["type"].(string)
	if !ok {
		return false
	}
	switch modelType {
	case "string":
		if _, ok := model["max"]; ok {
			return true
		}
		if fetchNumber(model, "min") > 2 {
			return true
		}
		if _, ok := model["pattern"]; ok {
			return true
		}
		if _, ok := model["enum"]; ok {
			return true
		}
		return false
	default:
		// Unsupported types
		return false
	}
}
