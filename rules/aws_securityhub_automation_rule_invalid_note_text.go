package rules

import (
	"fmt"
	"unicode/utf8"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/terraform-linters/tflint-ruleset-aws/project"
)

// awsSecurityHubAutomationRuleNoteTextMaxLength is the limit Security Hub enforces on
// the note text of an automation rule action. The API model does not declare it.
const awsSecurityHubAutomationRuleNoteTextMaxLength = 512

// AwsSecurityHubAutomationRuleInvalidNoteTextRule checks that the note text of an automation rule action is not longer than 512 characters
type AwsSecurityHubAutomationRuleInvalidNoteTextRule struct {
	tflint.DefaultRule

	resourceType string
}

// NewAwsSecurityHubAutomationRuleInvalidNoteTextRule returns new rule with default attributes
func NewAwsSecurityHubAutomationRuleInvalidNoteTextRule() *AwsSecurityHubAutomationRuleInvalidNoteTextRule {
	return &AwsSecurityHubAutomationRuleInvalidNoteTextRule{
		resourceType: "aws_securityhub_automation_rule",
	}
}

// Name returns the rule name
func (r *AwsSecurityHubAutomationRuleInvalidNoteTextRule) Name() string {
	return "aws_securityhub_automation_rule_invalid_note_text"
}

// Enabled returns whether the rule is enabled by default
func (r *AwsSecurityHubAutomationRuleInvalidNoteTextRule) Enabled() bool {
	return true
}

// Severity returns the rule severity
func (r *AwsSecurityHubAutomationRuleInvalidNoteTextRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule reference link
func (r *AwsSecurityHubAutomationRuleInvalidNoteTextRule) Link() string {
	return project.ReferenceLink(r.Name())
}

// Check checks the length of actions.finding_fields_update.note.text
func (r *AwsSecurityHubAutomationRuleInvalidNoteTextRule) Check(runner tflint.Runner) error {
	resources, err := runner.GetResourceContent(r.resourceType, &hclext.BodySchema{
		Blocks: []hclext.BlockSchema{
			{
				Type: "actions",
				Body: &hclext.BodySchema{
					Blocks: []hclext.BlockSchema{
						{
							Type: "finding_fields_update",
							Body: &hclext.BodySchema{
								Blocks: []hclext.BlockSchema{
									{
										Type: "note",
										Body: &hclext.BodySchema{
											Attributes: []hclext.AttributeSchema{{Name: "text"}},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}, nil)
	if err != nil {
		return err
	}

	for _, resource := range resources.Blocks {
		for _, actions := range resource.Body.Blocks {
			for _, update := range actions.Body.Blocks {
				for _, note := range update.Body.Blocks {
					attribute, exists := note.Body.Attributes["text"]
					if !exists {
						continue
					}

					err := runner.EvaluateExpr(attribute.Expr, func(text string) error {
						length := utf8.RuneCountInString(text)
						if length > awsSecurityHubAutomationRuleNoteTextMaxLength {
							return runner.EmitIssue(
								r,
								fmt.Sprintf("The note text is %d characters long and is limited to %d characters.", length, awsSecurityHubAutomationRuleNoteTextMaxLength),
								attribute.Expr.Range(),
							)
						}
						return nil
					}, nil)
					if err != nil {
						return err
					}
				}
			}
		}
	}

	return nil
}
