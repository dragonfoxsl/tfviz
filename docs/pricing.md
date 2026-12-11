# Offline change estimates

Pricing is opt-in and supported for `plan` reports only:

```bash
terraform show -json tfplan | tfviz plan --input - --output review.html \
  --pricing-file rates.json --usage-file usage.json --offline
```

`--usage-file` is optional. Without it, resources that have a fixed charge still
show that charge, with a warning that the price can vary with usage.

Supply your own versioned local JSON catalogue. tfviz does not fetch AWS prices,
validate rates against AWS, upload plans, or calculate your actual bill. The rate
date is supplied by you, not a claim that a rate is current. Review the catalogue
against your purchase terms before using an estimate for a decision.

## Try it without AWS credentials

From the repository root, build the CLI and render the existing synthetic fixtures.
The build may download development dependencies; report generation is offline.
These deliberately artificial rates are **not AWS quotes**.

```bash
make build
demo_dir="$(mktemp -d)"
bin/tfviz plan \
  --input testdata/pricing/expanded-plan.json \
  --pricing-file testdata/pricing/synthetic-rates-v2.json \
  --usage-file testdata/pricing/synthetic-usage.json \
  --offline --output "$demo_dir/pricing.html"
bin/tfviz plan \
  --input testdata/pricing/expanded-plan.json \
  --pricing-file testdata/pricing/synthetic-rates-v2.json \
  --offline --output "$demo_dir/no-usage.html"
printf 'Open these files in your browser:\n%s/pricing.html\n%s/no-usage.html\n' "$demo_dir" "$demo_dir"
```

Open the printed paths directly in a browser; no server is needed. In the default
Monthly view, `pricing.html` shows:

| Resource | Before | After | Delta |
| --- | --- | --- | --- |
| EBS volume `private_volume` | USD 1.00 | USD 2.00 | USD +1.00 |
| SQS queue `private_usage` | USD 0.00 | USD 12.35 | USD +12.35 |
| Resource-cost subtotal | USD 1.00 | USD 14.35 | USD +13.35 |

Select either resource to inspect its estimate. Changing **Cost period** in the
header or inspector updates both controls; Daily and Weekly are normalized
averages, not calendar invoices.

Compare `no-usage.html`: the EBS charge remains, but SQS is **Not estimated**,
not free. The subtotal is USD 1.00 before and USD 2.00 after, excluding that
unestimated resource. Even with usage supplied, these are partial estimates:
unmodeled charges, discounts and taxes remain excluded. Replace the fixtures
with your own plan, reviewed catalogue and usage assumptions for real decisions.

## Look up AWS public list prices

```bash
bin/tfviz price-query --service-code AmazonEC2 --product-region us-east-1
```

This opt-in command requires AWS CLI v2 and credentials with
`pricing:GetProducts`. Use `--profile` to select a profile, `--sku` to narrow
the lookup, and `--next-token` with the response's `NextToken` for another page.
The command queries the Pricing endpoint in `us-east-1`; `--product-region`
filters the product's region, not the endpoint. It prints AWS's JSON response
to stdout. It does not read a plan, upload usage, or change a catalogue.

Review the product, terms, unit, tiers, and public list price before copying
a matching rate into your local catalogue. These are not your negotiated rates
or actual charges. `tfviz plan --pricing-file … --offline` still uses the local
catalogue only. See [ADR 0006](decisions/0006-opt-in-price-query.md).

## Catalogue version 2

This example is **synthetic test data, not current or historical AWS pricing**:

```json
{
  "version": "2",
  "currency": "USD",
  "as_of": "2026-01-01",
  "rates": [
    {
      "resource_type": "aws_nat_gateway",
      "region": "us-east-1",
      "selectors": { "connectivity_type": "public" },
      "component": "gateway_hours",
      "unit": "hour",
      "unit_price": "0.1"
    },
    {
      "resource_type": "aws_nat_gateway",
      "region": "us-east-1",
      "selectors": { "connectivity_type": "public" },
      "component": "processed_gb",
      "unit": "GB",
      "unit_price": "0.05"
    }
  ]
}
```

Each rate names one component of one resource type. It must have exactly the
selectors listed below, and they must match known plan values exactly. Booleans
are written as the strings `"true"` and `"false"`.

| Resource type | Selectors | Fixed component (unit) | Usage components (unit) |
| --- | --- | --- | --- |
| `aws_instance` | `instance_type`, `ami`, `tenancy` | `instance_hours` (hour) | — |
| `aws_db_instance` | `instance_class`, `engine`, `multi_az`, `license_model` | `instance_hours` (hour) | — |
| `aws_ebs_volume` | `type` | `storage_gb_month` (GB-month), × `size` | — |
| `aws_nat_gateway` | `connectivity_type` | `gateway_hours` (hour) | `processed_gb` (GB) |
| `aws_lb` | `load_balancer_type` | `load_balancer_hours` (hour) | `capacity_unit_hours` (capacity-unit-hour) |
| `aws_eks_cluster` | `version`, `upgrade_policy.support_type` | `cluster_hours` (hour) | — |
| `aws_kms_key` | `key_usage`, `customer_master_key_spec`, `multi_region` | `key_month` (key-month) | `requests` (request) |
| `aws_secretsmanager_secret` | none | `secret_month` (secret-month) | `api_requests` (request) |
| `aws_elasticache_cluster` | `node_type`, `engine`, `engine_version` | `node_hours` (node-hour), × `num_cache_nodes` | — |
| `aws_redshift_cluster` | `node_type`, `cluster_type` | `node_hours` (node-hour), × `number_of_nodes` | — |
| `aws_vpc_endpoint` | `vpc_endpoint_type`, `service_name` | `endpoint_hours` (endpoint-hour), × subnets | `processed_gb` (GB) |
| `aws_s3_bucket` | none | none | `standard_storage_gb_month` (GB-month), `get_requests` (request), `put_requests` (request) |
| `aws_lambda_function` | `architecture`, `package_type`, `memory_size` | none | `requests` (request), `compute_gb_seconds` (GB-second) |
| `aws_sqs_queue` | `fifo_queue` | none | `requests` (request) |
| `aws_sns_topic` | `fifo_topic` | none | `publish_requests` (request), `http_deliveries` (delivery) |
| `aws_cloudwatch_log_group` | `log_group_class` | none | `ingested_gb` (GB), `stored_gb_month` (GB-month) |
| `aws_msk_cluster` | `broker_node_group_info.instance_type` | `broker_hours` (broker-hour), × `number_of_broker_nodes` | — |
| `aws_dynamodb_table` | `billing_mode`, `table_class` | none | `read_request_units` (read-request-unit), `write_request_units` (write-request-unit) |
| `aws_eip` | none | `address_hours` (hour) | — |
| `aws_msk_serverless_cluster` | none | `cluster_hours` (hour) | — |

AMI matching is intentional: the rate supplier must account for that image's
operating system and licensing. Only EC2 default tenancy, without Spot/market
options, is supported. The RDS hourly rate must already cover the selected
Single-AZ or Multi-AZ deployment; tfviz does not multiply it again. Only
Interface VPC endpoints are estimated. Aurora cluster instances and resource
types not listed are not estimated. MSK estimates cover provisioned brokers
only, not storage, throughput or transfer. MSK Serverless estimates cover
the cluster-hour charge only, not partition-hours, data or storage. Elastic
IP estimates cover one standard AWS-provided regional VPC address, not
customer-owned, custom-pool, or non-regional network border groups. DynamoDB estimates
cover on-demand request charges only: the plan must record an empty replica
list, and a null or empty table class is priced as `STANDARD`. Provide billed
monthly request units, not API call counts. Storage, backups, global tables
and provisioned capacity are not estimated.

On a create, some attributes are unknown until apply. When the plan's
configuration shows the attribute is not set, tfviz prices AWS's default:
an Elastic IP's domain (`vpc`), address pool (Amazon) and network border group
(its region); a KMS key's `multi_region` (`false`); a log group's
`log_group_class` and a DynamoDB table's `table_class` (`STANDARD`). An
attribute set to a value known only after apply stays unestimated. EC2 market
options are a block, which plan configuration does not record when it is
`dynamic`, so a new EC2 instance whose market options are unknown is not
estimated. See [ADR 0007](decisions/0007-provider-defaults-for-unset-attributes.md).

Currency is one three-uppercase-letter code for the entire catalogue. Amounts
use two decimal places (one displayed minor unit is 1/100 catalogue currency
unit); this is not a currency-conversion or currency-specific rounding service.
Unit prices are nonnegative decimal strings with at most twelve fractional
places and a maximum of 1,000,000 currency units per unit. No exponents,
duplicate keys/rates, unknown fields or extra selectors are accepted. Catalogues
are limited to 4 MiB and 10,000 rates and must be regular local files.

Version 1 catalogues still work. They price only EC2 and RDS instance-hours,
with `hourly_price` in place of `component`, `unit` and `unit_price`, and at
most six fractional places. Usage files need a version 2 catalogue.

## Usage file

Usage is keyed by Terraform address. Quantities are **monthly**, and each side
of the change is separate: tfviz never copies `before` to `after`.
Supply quantities only for `after` on creates and only for `before` on deletes.

```json
{
  "version": "1",
  "resources": {
    "aws_nat_gateway.main": {
      "before": { "processed_gb": "120" },
      "after": { "processed_gb": "150.5" }
    },
    "aws_sqs_queue.orders": {
      "after": { "requests": "2500000" }
    }
  }
}
```

Quantities are decimal strings with at most six fractional places, up to
1,000,000,000 per month. Every address must be a managed AWS resource in the
plan with a type listed above, and every metric a usage component of that type.
Anything else rejects the whole file. Files are limited to 4 MiB and 10,000
resources and must be regular local files. tfviz never exports usage quantities
or addresses from this file, only the amounts computed from them.

## When usage is missing

| Situation | Report shows |
| --- | --- |
| Fixed charge, all usage supplied | Fixed charge plus usage |
| Fixed charge, some or no usage supplied | The fixed charge, and any usage that can be compared, with a warning naming the metrics left out |
| Fixed charge, nothing tfviz can take as usage | The fixed charge, with a warning that other usage can change the price |
| Usage-only resource, no usage supplied | **Not estimated**, with a warning naming the metrics to supply |
| Usage-only resource, some usage supplied | Comparable usage, with a warning naming the metrics left out |

A usage metric contributes to the delta only if every existing side of the
change has both a quantity and a matching rate. An S3 update with GET quantities
on both sides and PUT quantities only before can still compare GET costs. PUT
is listed as excluded. With no comparable usage, a fixed charge can still be
compared; a usage-only resource may show a one-sided estimate but no delta.

The header counts how many resources have usage charges left out.

## Reading the estimates

- The **Cost period** control in the header and inspector switches between
  daily (24 hours), weekly (168 hours) and monthly (730 hours). Daily and weekly
  are normalised averages of the monthly figure, not calendar bills.
- Each resource shows before, after and signed delta beside its change details.
  Fixed hourly charges use `unit_price × 730`, and the resource's components are
  summed and rounded half-up to two decimal places once per resource, using
  fixed-point arithmetic.
- Regions are resolved independently for each side from explicit resource
  `region` or a compatible resource ARN. No region is guessed from an AZ,
  another resource, your default profile or the state bucket's region.
- Unknown, sensitive or missing required evidence, missing rates and unsupported
  resource/action types display **Not estimated**, not a zero-cost claim.
  Sensitivity on either side suppresses both sides' estimates and any usage
  warning derived from them.
- A confirmed create has a zero before cost; a confirmed delete has a zero
  after cost. Imports, data sources, reads and removal from state without
  destruction do not imply savings and are not estimated.
- The header is a **resource-cost subtotal**, not a full bill. Only resources
  with comparable estimates for both sides contribute. Coverage counts show
  how many resources are excluded, even if one side has a known cost.
- Replacements compare steady-state costs. Create-first replacements warn
  that temporary overlap is additional and **not estimated**. Neither overlap
  duration nor partial-month runtime can be inferred from a plan.
- Charges that have no component above, such as RDS storage, IOPS, backups and
  data transfer, along with discounts, reservations, Savings Plans, credits,
  free tiers and taxes, are excluded.
- Targeted/incomplete plans still describe only their reported scope. Existing
  completeness warnings remain authoritative; the subtotal is never a whole
  account or whole-estate forecast.

Reports remain self-contained and offline. Only computed amounts, broad regions,
fixed explanation text, fixed usage metric names, currency and date reach the
sanitised report model—not catalogue selectors, AMIs, rate entries, usage
quantities or file paths. `--safe-share` retains the estimates and regions;
costs and topology may themselves be confidential. Omit `--pricing-file` to
preserve the existing unpriced output.

`--strict` still checks infrastructure interpretation, not pricing coverage.
A missing price is a visible coverage gap rather than a failed plan report.
