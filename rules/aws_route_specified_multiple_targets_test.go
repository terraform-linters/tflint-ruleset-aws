package rules

import (
	"testing"

	hcl "github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func Test_AwsRouteSpecifiedMultipleTargets(t *testing.T) {
	cases := []struct {
		Name     string
		Content  string
		Expected helper.Issues
	}{
		{
			Name: "multiple route targets are specified",
			Content: `
resource "aws_route" "foo" {
    route_table_id = "rtb-1234abcd"
    gateway_id = "igw-1234abcd"
    egress_only_gateway_id = "eigw-1234abcd"
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAwsRouteSpecifiedMultipleTargetsRule(),
					Message: "More than one routing target specified. It must be one.",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 27},
					},
				},
			},
		},
		{
			Name: "single a route target is specified",
			Content: `
resource "aws_route" "foo" {
    route_table_id = "rtb-1234abcd"
    gateway_id = "igw-1234abcd"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "gateway_id and core_network_arn are both specified",
			Content: `
resource "aws_route" "foo" {
    route_table_id = "rtb-1234abcd"
    gateway_id = "igw-1234abcd"
    core_network_arn = "arn:aws:networkmanager::230703758040:core-network/core-network-0ce39423cf52b4c76"
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAwsRouteSpecifiedMultipleTargetsRule(),
					Message: "More than one routing target specified. It must be one.",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 27},
					},
				},
			},
		},
		{
			Name: "gateway_id and odb_network_arn are both specified",
			Content: `
resource "aws_route" "foo" {
    route_table_id = "rtb-1234abcd"
    gateway_id = "igw-1234abcd"
    odb_network_arn = "arn:aws:odb:us-east-1:230703758040:odb-network/odbnet-abcd1234"
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAwsRouteSpecifiedMultipleTargetsRule(),
					Message: "More than one routing target specified. It must be one.",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 27},
					},
				},
			},
		},
		{
			Name: "multiple targes found, but the second one is null",
			Content: `
resource "aws_route" "foo" {
    route_table_id = "rtb-1234abcd"
    gateway_id = "igw-1234abcd"
    egress_only_gateway_id = null
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "targets chosen by an unknown condition",
			Content: `
variable "use_nat" {
  type = bool
}

resource "aws_route" "foo" {
    route_table_id = "rtb-1234abcd"
    nat_gateway_id = var.use_nat ? "nat-1234abcd" : null
    gateway_id = var.use_nat ? null : "igw-1234abcd"
}`,
			Expected: helper.Issues{},
		},
	}

	rule := NewAwsRouteSpecifiedMultipleTargetsRule()

	for _, tc := range cases {
		runner := helper.TestRunner(t, map[string]string{"resource.tf": tc.Content})

		if err := rule.Check(runner); err != nil {
			t.Fatalf("Unexpected error occurred: %s", err)
		}

		helper.AssertIssues(t, tc.Expected, runner.Issues)
	}
}
