package pricing

import (
	"encoding/json"
	"testing"

	"github.com/danushkastanley/tfviz/internal/input"
)

// planned reads one resource change, with its configuration expressions when
// expressions is non-nil, through the real plan reader.
func planned(t *testing.T, typ string, actions []string, before, after, unknown, expressions map[string]any) (input.Resource, *input.Config) {
	t.Helper()
	var b any
	if before != nil {
		b = before
	}
	doc := map[string]any{"format_version": "1.2", "resource_changes": []any{map[string]any{
		"address": typ + ".x", "mode": "managed", "type": typ, "name": "x", "provider_name": "registry.terraform.io/hashicorp/aws",
		"change": map[string]any{"actions": actions, "before": b, "after": after, "after_unknown": unknown},
	}}}
	if expressions != nil {
		doc["configuration"] = map[string]any{"root_module": map[string]any{"resources": []any{map[string]any{
			"address": typ + ".x", "mode": "managed", "type": typ, "name": "x", "provider_config_key": "aws", "expressions": expressions,
		}}}}
	}
	data, _ := json.Marshal(doc)
	snap, err := input.Read(data, input.KindPlan)
	if err != nil {
		t.Fatal(err)
	}
	return snap.Resources[0], snap.Config
}

func TestProviderDefaultsForUnsetAttributes(t *testing.T) {
	kms := map[string]any{"region": "us-east-1", "key_usage": "ENCRYPT_DECRYPT", "customer_master_key_spec": "SYMMETRIC_DEFAULT"}
	kmsUnknown := map[string]any{"multi_region": true, "arn": true}
	kmsExprs := map[string]any{"description": map[string]any{"constant_value": "k"}}
	eip := map[string]any{"region": "us-east-1", "domain": "vpc"}
	eipUnknown := map[string]any{"public_ipv4_pool": true, "network_border_group": true, "arn": true}
	eipExprs := map[string]any{"domain": map[string]any{"constant_value": "vpc"}}
	ref := map[string]any{"references": []any{"aws_vpc.main.id", "aws_vpc.main"}}
	withKey := func(m map[string]any, k string, v any) map[string]any {
		out := map[string]any{k: v}
		for key, val := range m {
			out[key] = val
		}
		return out
	}
	for _, tc := range []struct {
		name, typ                     string
		actions                       []string
		before, after, unknown, exprs map[string]any
		useConfig                     bool
		want                          int64 // monthly cents; -1 means not estimated
	}{
		{"kms create, unset", "aws_kms_key", []string{"create"}, nil, kms, kmsUnknown, kmsExprs, true, 10},
		{"kms create, set to unknown", "aws_kms_key", []string{"create"}, nil, kms, kmsUnknown, withKey(kmsExprs, "multi_region", ref), true, -1},
		{"kms create, no configuration", "aws_kms_key", []string{"create"}, nil, kms, kmsUnknown, nil, true, -1},
		{"kms create, config not supplied", "aws_kms_key", []string{"create"}, nil, kms, kmsUnknown, kmsExprs, false, -1},
		{"kms update, unset", "aws_kms_key", []string{"update"}, withKey(kms, "multi_region", false), kms, kmsUnknown, kmsExprs, true, -1},
		{"eip create, unset", "aws_eip", []string{"create"}, nil, eip, eipUnknown, eipExprs, true, 7300},
		{"eip create, pool set to unknown", "aws_eip", []string{"create"}, nil, eip, eipUnknown, withKey(eipExprs, "public_ipv4_pool", ref), true, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c *Catalogue
			if tc.typ == "aws_kms_key" {
				c = expanded(t, tc.typ, `{"key_usage":"ENCRYPT_DECRYPT","customer_master_key_spec":"SYMMETRIC_DEFAULT","multi_region":"false"}`, "key_month", "key-month")
			} else {
				c = expanded(t, tc.typ, `{}`, "address_hours", "hour")
			}
			r, config := planned(t, tc.typ, tc.actions, tc.before, tc.after, tc.unknown, tc.exprs)
			if tc.useConfig {
				c.UseConfig(config)
			}
			got := c.Estimate(r).AfterMonthlyCents
			if tc.want < 0 {
				if got != nil {
					t.Fatalf("priced %d cents; want not estimated", *got)
				}
				return
			}
			amount(t, got, tc.want)
		})
	}
}
