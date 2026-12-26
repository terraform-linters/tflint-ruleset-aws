//go:build generators

package main

import (
	"fmt"
	"sort"

	tfjson "github.com/hashicorp/terraform-json"
	"github.com/terraform-linters/tflint-ruleset-aws/rules/genutils"
)

type definition struct {
	Rules []rule `hcl:"rule,block"`
}

type rule struct {
	Name         string `hcl:"name,label"`
	Resource     string `hcl:"resource"`
	Attribute    string `hcl:"attribute"`
	SourceAction string `hcl:"source_action"`
	Template     string `hcl:"template"`
}

type ruleMeta struct {
	RuleName      string
	RuleNameCC    string
	ResourceType  string
	AttributeName string
	DataType      string
	ActionName    string
	Template      string
}

type providerMeta struct {
	RuleNameCCList []string
}

func main() {
	genutils.Main(genutils.Files(generate))
}

func generate(provider *tfjson.ProviderSchema) ([]genutils.File, error) {
	definitions, err := genutils.ReadHCL[definition]("./definitions/*.hcl")
	if err != nil {
		return nil, err
	}

	providerMeta := &providerMeta{}
	var files []genutils.File
	for _, def := range definitions {
		for _, rule := range def.Rules {
			attributeType, err := dataType(provider, rule.Resource, rule.Attribute)
			if err != nil {
				return nil, err
			}
			meta := &ruleMeta{
				RuleName:      rule.Name,
				RuleNameCC:    genutils.ToCamel(rule.Name),
				ResourceType:  rule.Resource,
				AttributeName: rule.Attribute,
				DataType:      attributeType,
				ActionName:    rule.SourceAction,
				Template:      rule.Template,
			}

			files = append(files, genutils.File{Name: rule.Name + ".go", Template: "rule.go.tmpl", Data: meta})
			providerMeta.RuleNameCCList = append(providerMeta.RuleNameCCList, meta.RuleNameCC)
		}
	}
	sort.Strings(providerMeta.RuleNameCCList)

	return append(files, genutils.File{Name: "provider.go", Template: "provider.go.tmpl", Data: providerMeta}), nil
}

func dataType(provider *tfjson.ProviderSchema, resource, attribute string) (string, error) {
	resourceSchema, ok := provider.ResourceSchemas[resource]
	if !ok {
		return "", fmt.Errorf("resource `%s` not found in the Terraform schema", resource)
	}
	attrSchema, ok := resourceSchema.Block.Attributes[attribute]
	if !ok {
		return "", fmt.Errorf("`%s.%s` not found in the Terraform schema", resource, attribute)
	}

	if ty := attrSchema.AttributeType.FriendlyName(); ty == "string" {
		return "string", nil
	} else if attrSchema.AttributeType.IsSetType() || attrSchema.AttributeType.IsListType() {
		return "list", nil
	}

	return "", fmt.Errorf("unexpected type of `%s.%s`: %s", resource, attribute, attrSchema.AttributeType.FriendlyName())
}
