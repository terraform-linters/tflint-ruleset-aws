package rules

import (
	"fmt"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/terraform-linters/tflint-ruleset-aws/project"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
)

// AwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule checks that deployment_maximum_percent
// is greater than 100 when Availability Zone rebalancing is enabled
type AwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule struct {
	tflint.DefaultRule

	resourceType                string
	maximumPercentAttribute     string
	rebalancingAttribute        string
	schedulingStrategyAttribute string
	launchTypeAttribute         string
}

// NewAwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule returns new rule with default attributes
func NewAwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule() *AwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule {
	return &AwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule{
		resourceType:                "aws_ecs_service",
		maximumPercentAttribute:     "deployment_maximum_percent",
		rebalancingAttribute:        "availability_zone_rebalancing",
		schedulingStrategyAttribute: "scheduling_strategy",
		launchTypeAttribute:         "launch_type",
	}
}

// Name returns the rule name
func (r *AwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule) Name() string {
	return "aws_ecs_service_invalid_az_rebalancing_with_maximum_percent"
}

// Enabled returns whether the rule is enabled by default
func (r *AwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule) Enabled() bool {
	return true
}

// Severity returns the rule severity
func (r *AwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule reference link
func (r *AwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule) Link() string {
	return project.ReferenceLink(r.Name())
}

// Check checks whether deployment_maximum_percent is 100 or less while Availability Zone rebalancing is enabled
func (r *AwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule) Check(runner tflint.Runner) error {
	resources, err := runner.GetResourceContent(r.resourceType, &hclext.BodySchema{
		Attributes: []hclext.AttributeSchema{
			{Name: r.maximumPercentAttribute},
			{Name: r.rebalancingAttribute},
			{Name: r.schedulingStrategyAttribute},
			{Name: r.launchTypeAttribute},
		},
	}, nil)
	if err != nil {
		return err
	}

	for _, resource := range resources.Blocks {
		// Only check services that explicitly enable rebalancing. When the argument is not set,
		// the effective value depends on the current state of the service, which cannot be known here.
		enabled, err := r.attributeEquals(runner, resource, r.rebalancingAttribute, "ENABLED")
		if err != nil {
			return err
		}
		if !enabled {
			continue
		}

		maximumPercentAttr, exists := resource.Body.Attributes[r.maximumPercentAttribute]
		if !exists {
			// The default value is 200
			continue
		}

		lessThanOrEqualTo100 := false
		err = runner.EvaluateExpr(maximumPercentAttr.Expr, func(val cty.Value) error {
			if !val.IsKnown() || val.IsNull() {
				return nil
			}
			number, err := convert.Convert(val, cty.Number)
			if err != nil {
				return nil
			}
			lessThanOrEqualTo100 = number.LessThanOrEqualTo(cty.NumberIntVal(100)).True()
			return nil
		}, nil)
		if err != nil {
			return err
		}
		if !lessThanOrEqualTo100 {
			continue
		}

		// Availability Zone rebalancing is not available for these services, so the API rejects them for another reason
		unsupported, err := r.attributeEquals(runner, resource, r.schedulingStrategyAttribute, "DAEMON")
		if err != nil {
			return err
		}
		if unsupported {
			continue
		}
		unsupported, err = r.attributeEquals(runner, resource, r.launchTypeAttribute, "EXTERNAL")
		if err != nil {
			return err
		}
		if unsupported {
			continue
		}

		if err := runner.EmitIssue(
			r,
			fmt.Sprintf("%s must be greater than 100 when %s is ENABLED", r.maximumPercentAttribute, r.rebalancingAttribute),
			maximumPercentAttr.Expr.Range(),
		); err != nil {
			return err
		}
	}

	return nil
}

func (r *AwsEcsServiceInvalidAzRebalancingWithMaximumPercentRule) attributeEquals(runner tflint.Runner, resource *hclext.Block, name string, want string) (bool, error) {
	attr, exists := resource.Body.Attributes[name]
	if !exists {
		return false, nil
	}

	equals := false
	err := runner.EvaluateExpr(attr.Expr, func(val cty.Value) error {
		if !val.IsKnown() || val.IsNull() || val.Type() != cty.String {
			return nil
		}
		equals = val.AsString() == want
		return nil
	}, nil)

	return equals, err
}
