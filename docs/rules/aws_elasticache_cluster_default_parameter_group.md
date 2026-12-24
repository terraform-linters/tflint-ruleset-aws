# aws_elasticache_cluster_default_parameter_group

Disallow using default parameter group.

## Configuration

```hcl
rule "aws_elasticache_cluster_default_parameter_group" {
  enabled = true
}
```

## Example

```hcl
resource "aws_elasticache_cluster" "redis" {
  cluster_id           = "app"
  engine               = "redis"
  engine_version       = "7.1"
  node_type            = "cache.m7g.large"
  num_cache_nodes      = 1
  parameter_group_name = "default.redis7" // default parameter group!
}
```

```
$ tflint
1 issue(s) found:

Notice: "default.redis7" is default parameter group. You cannot edit it. (aws_elasticache_cluster_default_parameter_group)

  on template.tf line 7:
   7:   parameter_group_name = "default.redis7" // default parameter group!

```

## Why

You cannot change parameter values in a default parameter group. To change one, you need a custom parameter group.

Most configurations do not need this rule. You can [assign a custom parameter group](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/ParameterGroups.Engine.html) to an existing cluster at any time. With Valkey and Redis OSS, conditionally modifiable parameters must have the same values in both groups.

Enable this rule if you want every cluster to start with a custom parameter group, so that changing a parameter later does not involve switching groups.

## How To Fix

Create a parameter group and set `parameter_group_name` to its name.

If you do not need custom values, you can remove `parameter_group_name`. AWS then uses the default parameter group for the engine version.
