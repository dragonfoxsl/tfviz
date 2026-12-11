# ADR 0006: Separate AWS public-rate lookup from report generation

`tfviz price-query` explicitly calls AWS Price List `GetProducts` through the
user's AWS CLI v2, using only user-entered product filters. It uses the CLI's
credential chain, returns one page of AWS JSON, and writes no catalogue.

Offline estimates keep using reviewed local rates. We do not guess which AWS
SKU, term, tier, or unit maps to a Terraform resource, or send plan attributes
to AWS. Automatic catalogue refresh and account-specific discounts are out of scope.