# ADR 0007: Provider defaults for unset attributes on create

- **Status:** Accepted
- **Amends:** [ADR 0005](0005-usage-aware-estimates.md)

## Context

A plan records many optional, provider-computed attributes as unknown on
create. With AWS provider 6.67, a new Elastic IP's `public_ipv4_pool` and
`network_border_group`, a new KMS key's `multi_region` and a new log group's
`log_group_class` are all unknown until apply. Unknown pricing evidence is
never priced, so these common creates were never estimated.

An unknown value can mean "not configured, AWS applies its default" or
"configured from a value known only after apply". The plan's `configuration`
section tells them apart for attributes: every configured attribute has an
expression there. It does not for blocks: Terraform omits `dynamic` blocks
from it. In a real plan, an instance with a `dynamic "instance_market_options"`
spot block whose `for_each` is unknown looks the same as an on-demand one.

## Decision

On a create (including the create half of a replacement), an unknown attribute
takes AWS's documented default only when the plan's configuration for that
resource is present and has no expression for the attribute. The defaults are
a fixed table in code:

| Resource | Attribute | Default |
| --- | --- | --- |
| `aws_eip` | `domain` | `vpc` |
| `aws_eip` | `public_ipv4_pool` | Amazon pool |
| `aws_eip` | `network_border_group` | the resource's region |
| `aws_kms_key` | `multi_region` | `false` |
| `aws_cloudwatch_log_group` | `log_group_class` | `STANDARD` |
| `aws_dynamodb_table` | `table_class` | `STANDARD` |

A configured attribute, a missing configuration section, an update and any
sensitive value keep the existing behaviour: not estimated or withheld. Only
attribute names are read from configuration, never values.

EC2 `instance_market_options` is a block and is excluded. EC2 creates stay
unestimated until the plan shows the market options are empty.

## Consequences

Common Elastic IP, KMS and log-group creates are estimated. The table must be
reviewed when the provider changes a default, and a new entry must be an
attribute, never a block.
