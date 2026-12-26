package main

import (
	"bufio"
	"fmt"
	"go/format"
	"os"
	"strings"

	"github.com/dave/dst"
	"github.com/dave/dst/decorator"
	"github.com/terraform-linters/tflint-ruleset-aws/rules/genutils"
)

type metadata struct {
	RuleName   string
	RuleNameCC string
}

func main() {
	genutils.Main(run)
}

func run() error {
	buf := bufio.NewReader(os.Stdin)
	fmt.Print("Rule name? (e.g. aws_instance_invalid_type): ")
	ruleName, err := buf.ReadString('\n')
	if err != nil {
		return err
	}
	ruleName = strings.Trim(ruleName, "\n")

	meta := &metadata{RuleNameCC: genutils.ToCamel(ruleName), RuleName: ruleName}

	files := []genutils.File{
		{Name: fmt.Sprintf("rules/%s.go", ruleName), Template: "rules/rule.go.tmpl", Data: meta},
		{Name: fmt.Sprintf("rules/%s_test.go", ruleName), Template: "rules/rule_test.go.tmpl", Data: meta},
		{Name: fmt.Sprintf("docs/rules/%s.md", ruleName), Template: "docs/rules/rule.md.tmpl", Data: meta},
	}
	if err := genutils.WriteFiles(files); err != nil {
		return err
	}
	for _, file := range files {
		fmt.Printf("Created: %s\n", file.Name)
	}

	src, err := os.ReadFile("rules/provider.go")
	if err != nil {
		return err
	}
	dstf, err := decorator.Parse(src)
	if err != nil {
		return err
	}

	dst.Inspect(dstf, func(n dst.Node) bool {
		switch node := n.(type) {
		case *dst.CompositeLit:
			expr := &dst.CallExpr{
				Fun: &dst.Ident{
					Name: fmt.Sprintf("New%sRule", meta.RuleNameCC),
				},
			}
			expr.Decs.Before = dst.NewLine
			expr.Decs.After = dst.NewLine
			node.Elts = append(node.Elts, expr)
		}
		return true
	})

	fset, astf, err := decorator.RestoreFile(dstf)
	if err != nil {
		return err
	}

	fp, err := os.OpenFile("rules/provider.go", os.O_RDWR, 0755)
	if err != nil {
		return err
	}
	if err := format.Node(fp, fset, astf); err != nil {
		return err
	}
	fmt.Println("Modified: rules/provider.go")

	fmt.Println(`
TODO:
1. Remove all "TODO" comments from generated files.
2. Write implementation of the rule.
3. Add a link to the generated documentation into docs/rules/README.md`)

	return nil
}
