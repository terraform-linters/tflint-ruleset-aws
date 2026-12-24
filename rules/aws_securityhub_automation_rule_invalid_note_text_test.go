package rules

import (
	"strings"
	"testing"

	hcl "github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func Test_AwsSecurityHubAutomationRuleInvalidNoteText(t *testing.T) {
	cases := []struct {
		Name     string
		Content  string
		Expected helper.Issues
	}{
		{
			Name: "note text is too long",
			Content: `
resource "aws_securityhub_automation_rule" "example" {
  description = "Suppress a control"
  rule_name   = "example"
  rule_order  = 1

  actions {
    type = "FINDING_FIELDS_UPDATE"

    finding_fields_update {
      note {
        text       = "` + strings.Repeat("a", 513) + `"
        updated_by = "terraform"
      }
    }
  }
}
`,
			Expected: helper.Issues{
				{
					Rule:    NewAwsSecurityHubAutomationRuleInvalidNoteTextRule(),
					Message: "The note text is 513 characters long and is limited to 512 characters.",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 12, Column: 22},
						End:      hcl.Pos{Line: 12, Column: 537},
					},
				},
			},
		},
		{
			Name: "note text is at the limit",
			Content: `
resource "aws_securityhub_automation_rule" "example" {
  description = "Suppress a control"
  rule_name   = "example"
  rule_order  = 1

  actions {
    type = "FINDING_FIELDS_UPDATE"

    finding_fields_update {
      note {
        text       = "` + strings.Repeat("a", 512) + `"
        updated_by = "terraform"
      }
    }
  }
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "multibyte characters are counted as characters",
			Content: `
resource "aws_securityhub_automation_rule" "example" {
  description = "Suppress a control"
  rule_name   = "example"
  rule_order  = 1

  actions {
    type = "FINDING_FIELDS_UPDATE"

    finding_fields_update {
      note {
        text       = "` + strings.Repeat("é", 512) + `"
        updated_by = "terraform"
      }
    }
  }
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "no note",
			Content: `
resource "aws_securityhub_automation_rule" "example" {
  description = "Suppress a control"
  rule_name   = "example"
  rule_order  = 1

  actions {
    type = "FINDING_FIELDS_UPDATE"

    finding_fields_update {
      workflow {
        status = "SUPPRESSED"
      }
    }
  }
}
`,
			Expected: helper.Issues{},
		},
	}

	rule := NewAwsSecurityHubAutomationRuleInvalidNoteTextRule()

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			runner := helper.TestRunner(t, map[string]string{"resource.tf": tc.Content})

			if err := rule.Check(runner); err != nil {
				t.Fatalf("Unexpected error occurred: %s", err)
			}

			helper.AssertIssues(t, tc.Expected, runner.Issues)
		})
	}
}
