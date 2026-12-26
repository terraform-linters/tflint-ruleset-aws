//go:build generators

package main

import "github.com/terraform-linters/tflint-ruleset-aws/rules/genutils"

type providerMeta struct {
	RuleNameCCList []string
}

func providerFile(ruleNames []string) genutils.File {
	meta := &providerMeta{}

	for _, ruleName := range ruleNames {
		meta.RuleNameCCList = append(meta.RuleNameCCList, genutils.ToCamel(ruleName))
	}

	return genutils.File{Name: "provider.go", Template: "provider.go.tmpl", Data: meta}
}
