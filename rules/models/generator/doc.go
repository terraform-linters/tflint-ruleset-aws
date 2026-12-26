//go:build generators

package main

import "github.com/terraform-linters/tflint-ruleset-aws/rules/genutils"

type docMeta struct {
	RuleNames []string
}

func docFile(ruleNames []string) genutils.File {
	return genutils.File{
		Name:     "../../docs/rules/README.md",
		Template: "../../docs/rules/README.md.tmpl",
		Data:     &docMeta{RuleNames: ruleNames},
	}
}
