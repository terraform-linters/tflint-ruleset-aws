# aws_elasticache_replication_group_default_parameter_group

Disallow using default parameter group.

## Configuration

```hcl
rule "aws_elasticache_replication_group_default_parameter_group" {
  enabled = true
}
```

## Example

```hcl
resource "aws_elasticache_replication_group" "redis" {
  replication_group_id = "app"
  description          = "app"
  engine               = "redis"
  engine_version       = "7.1"
  node_type            = "cache.m7g.large"
  num_cache_clusters   = 2
  parameter_group_name = "default.redis7" // default parameter group!
}
```

```
$ tflint
1 issue(s) found:

Notice: "default.redis7" is default parameter group. You cannot edit it. (aws_elasticache_replication_group_default_parameter_group)

  on template.tf line 8:
   8:   parameter_group_name = "default.redis7" // default parameter group!

```

## Why

You cannot change parameter values in a default parameter group. To change one, you need a custom parameter group.

Most configurations do not need this rule. You can [assign a custom parameter group](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/ParameterGroups.Engine.html) to an existing replication group, as long as conditionally modifiable parameters have the same values in both groups.

Enable this rule if you want every replication group to start with a custom parameter group, so that changing a parameter later does not involve switching groups.

## How To Fix

Create a parameter group and set `parameter_group_name` to its name.

If you do not need custom values, you can remove `parameter_group_name`. AWS then uses the default parameter group for the engine version. Cluster mode is the exception. It needs a parameter group that sets `cluster-enabled`, so use a custom group or leave this rule disabled if you want a default group such as `default.redis7.cluster.on`.
