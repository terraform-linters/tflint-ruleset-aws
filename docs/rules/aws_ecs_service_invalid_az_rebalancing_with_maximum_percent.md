# aws_ecs_service_invalid_az_rebalancing_with_maximum_percent

Disallow `deployment_maximum_percent` of 100 or less when Availability Zone rebalancing is enabled.

## Example

```hcl
resource "aws_ecs_service" "example" {
  name                               = "example"
  deployment_maximum_percent         = 100
  deployment_minimum_healthy_percent = 0
  availability_zone_rebalancing      = "ENABLED"
}
```

```
$ tflint
1 issue(s) found:

Error: deployment_maximum_percent must be greater than 100 when availability_zone_rebalancing is ENABLED (aws_ecs_service_invalid_az_rebalancing_with_maximum_percent)

  on template.tf line 3:
   3:   deployment_maximum_percent         = 100
```

## Why

Amazon ECS does not support Availability Zone rebalancing for services that use 100% for `maximumPercent`. `terraform plan` succeeds, but `terraform apply` fails with the following error:

```
InvalidParameterException: The service couldn't be updated because Availability Zone Rebalancing does not support maximumPercent <= 100 % as deployment configuration.
```

This rule only reports services that set `availability_zone_rebalancing = "ENABLED"`. When the argument is not set, the effective value depends on the current state of the service: CreateService defaults to `ENABLED` for eligible services, while UpdateService keeps the existing value. If you set `deployment_maximum_percent` to 100 or less, set `availability_zone_rebalancing` explicitly.

This rule ignores services that cannot use Availability Zone rebalancing (`scheduling_strategy = "DAEMON"` or `launch_type = "EXTERNAL"`).

## How To Fix

Set `deployment_maximum_percent` to a value greater than 100, or set `availability_zone_rebalancing = "DISABLED"`.

See also:

- https://docs.aws.amazon.com/AmazonECS/latest/developerguide/service-rebalancing.html
- https://registry.terraform.io/providers/hashicorp/aws/latest/docs/resources/ecs_service#argument-reference
