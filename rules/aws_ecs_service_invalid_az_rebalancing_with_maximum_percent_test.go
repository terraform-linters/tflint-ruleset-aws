package rules

import (
	"testing"

	hcl "github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func Test_AwsEcsServiceInvalidAzRebalancingWithMaximumPercent(t *testing.T) {
	cases := []struct {
		Name     string
		Content  string
		Expected helper.Issues
	}{
		{
			Name: "rebalancing is enabled and maximum percent is 100",
			Content: `
resource "aws_ecs_service" "foo" {
  deployment_maximum_percent    = 100
  availability_zone_rebalancing = "ENABLED"
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule(),
					Message: "deployment_maximum_percent must be greater than 100 when availability_zone_rebalancing is ENABLED",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 3, Column: 35},
						End:      hcl.Pos{Line: 3, Column: 38},
					},
				},
			},
		},
		{
			Name: "rebalancing is enabled and maximum percent is less than 100",
			Content: `
resource "aws_ecs_service" "foo" {
  deployment_maximum_percent    = 50
  availability_zone_rebalancing = "ENABLED"
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule(),
					Message: "deployment_maximum_percent must be greater than 100 when availability_zone_rebalancing is ENABLED",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 3, Column: 35},
						End:      hcl.Pos{Line: 3, Column: 37},
					},
				},
			},
		},
		{
			Name: "rebalancing is not set",
			Content: `
resource "aws_ecs_service" "foo" {
  deployment_maximum_percent = 100
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "rebalancing is null",
			Content: `
resource "aws_ecs_service" "foo" {
  deployment_maximum_percent    = 100
  availability_zone_rebalancing = null
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "values come from variables with defaults",
			Content: `
variable "maximum_percent" {
  default = 100
}

variable "rebalancing" {
  default = "ENABLED"
}

resource "aws_ecs_service" "foo" {
  deployment_maximum_percent    = var.maximum_percent
  availability_zone_rebalancing = var.rebalancing
}`,
			Expected: helper.Issues{
				{
					Rule:    NewAwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule(),
					Message: "deployment_maximum_percent must be greater than 100 when availability_zone_rebalancing is ENABLED",
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 11, Column: 35},
						End:      hcl.Pos{Line: 11, Column: 54},
					},
				},
			},
		},
		{
			Name: "rebalancing is disabled",
			Content: `
resource "aws_ecs_service" "foo" {
  deployment_maximum_percent    = 100
  availability_zone_rebalancing = "DISABLED"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "maximum percent is greater than 100",
			Content: `
resource "aws_ecs_service" "foo" {
  deployment_maximum_percent    = 200
  availability_zone_rebalancing = "ENABLED"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "maximum percent is not set",
			Content: `
resource "aws_ecs_service" "foo" {
  availability_zone_rebalancing = "ENABLED"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "daemon services do not support rebalancing",
			Content: `
resource "aws_ecs_service" "foo" {
  scheduling_strategy           = "DAEMON"
  deployment_maximum_percent    = 100
  availability_zone_rebalancing = "ENABLED"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "external launch type does not support rebalancing",
			Content: `
resource "aws_ecs_service" "foo" {
  launch_type                   = "EXTERNAL"
  deployment_maximum_percent    = 100
  availability_zone_rebalancing = "ENABLED"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "maximum percent is unknown",
			Content: `
variable "maximum_percent" {
  type = number
}

resource "aws_ecs_service" "foo" {
  deployment_maximum_percent    = var.maximum_percent
  availability_zone_rebalancing = "ENABLED"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "rebalancing is unknown",
			Content: `
variable "rebalancing" {
  type = string
}

resource "aws_ecs_service" "foo" {
  deployment_maximum_percent    = 100
  availability_zone_rebalancing = var.rebalancing
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "maximum percent is sensitive",
			Content: `
variable "maximum_percent" {
  type      = number
  default   = 100
  sensitive = true
}

resource "aws_ecs_service" "foo" {
  deployment_maximum_percent    = var.maximum_percent
  availability_zone_rebalancing = "ENABLED"
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "rebalancing is sensitive",
			Content: `
variable "rebalancing" {
  type      = string
  default   = "ENABLED"
  sensitive = true
}

resource "aws_ecs_service" "foo" {
  deployment_maximum_percent    = 100
  availability_zone_rebalancing = var.rebalancing
}`,
			Expected: helper.Issues{},
		},
	}

	rule := NewAwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule()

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
