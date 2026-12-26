package rules

import (
	"testing"

	hcl "github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func Test_AwsInstancePreviousType(t *testing.T) {
	cases := []struct {
		Name     string
		Content  string
		Expected helper.Issues
	}{
		{
			Name: "t1.micro is previous type",
			Content: `
resource "aws_instance" "web" {
    instance_type = "t1.micro"
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAwsInstancePreviousTypeRule(),
					Message: "\"t1.micro\" is previous generation instance type.",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 3, Column: 21},
						End:      hcl.Pos{Line: 3, Column: 31},
					},
				},
			},
		},
		{
			Name: "t2.micro is not previous type",
			Content: `
resource "aws_instance" "web" {
    instance_type = "t2.micro"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "m4.large is previous type",
			Content: `
resource "aws_instance" "web" {
    instance_type = "m4.large"
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAwsInstancePreviousTypeRule(),
					Message: "\"m4.large\" is previous generation instance type.",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 3, Column: 21},
						End:      hcl.Pos{Line: 3, Column: 31},
					},
				},
			},
		},
		{
			Name: "p3dn.24xlarge is previous type",
			Content: `
resource "aws_instance" "web" {
    instance_type = "p3dn.24xlarge"
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAwsInstancePreviousTypeRule(),
					Message: "\"p3dn.24xlarge\" is previous generation instance type.",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 3, Column: 21},
						End:      hcl.Pos{Line: 3, Column: 36},
					},
				},
			},
		},
		{
			Name: "p3.2xlarge is not previous type",
			Content: `
resource "aws_instance" "web" {
    instance_type = "p3.2xlarge"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "g3s.xlarge is not previous type",
			Content: `
resource "aws_instance" "web" {
    instance_type = "g3s.xlarge"
}`,
			Expected: helper.Issues{},
		},
	}

	rule := NewAwsInstancePreviousTypeRule()

	for _, tc := range cases {
		runner := helper.TestRunner(t, map[string]string{"resource.tf": tc.Content})

		if err := rule.Check(runner); err != nil {
			t.Fatalf("Unexpected error occurred: %s", err)
		}

		helper.AssertIssues(t, tc.Expected, runner.Issues)
	}
}
