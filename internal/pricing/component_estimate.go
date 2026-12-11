package pricing

import (
	"math/big"
	"sort"

	"github.com/danushkastanley/tfviz/internal/input"
)

func (c *Catalogue) rateKey(typ string, v input.Value, d defaults) (string, string, bool) {
	region := regionOf(v, typ)
	if region == "" {
		return "", "", false
	}
	selectors := map[string]string{}
	for _, key := range selectorKeys(typ) {
		s, ok := selector(v, key)
		if d.unset(v, key) {
			s, ok = d[key], true
		}
		if !ok {
			return "", region, false
		}
		selectors[key] = s
	}
	if !validSelectors(typ, selectors) || (typ == "aws_instance" && !onDemand(v)) {
		return "", region, false
	}
	if typ == "aws_dynamodb_table" {
		replicas := v.Field("replica")
		if replicas.Kind() != input.KindList || len(replicas.Items()) != 0 {
			return "", region, false
		}
	}
	if typ == "aws_eip" {
		domain, _ := v.Field("domain").String()
		if d.unset(v, "domain") {
			domain = d["domain"]
		}
		pool := d.unset(v, "public_ipv4_pool") || emptyOr(v.Field("public_ipv4_pool"), "amazon")
		border := d.unset(v, "network_border_group") || emptyOr(v.Field("network_border_group"), region)
		if domain != "vpc" || !pool || !border || !emptyOr(v.Field("customer_owned_ipv4_pool"), "") {
			return "", region, false
		}
	}
	return identity(typ, region, selectors), region, true
}

func emptyOr(v input.Value, allowed string) bool {
	s, ok := v.String()
	return v.Kind() == input.KindNull || (ok && (s == "" || s == allowed))
}

// comparableUsage keeps only metrics that every live side can price, so a
// delta never compares different component sets.
func (c *Catalogue) comparableUsage(r input.Resource, action string, d defaults) (map[string]map[string]int64, []string) {
	sides := map[string]input.Value{"before": r.Before, "after": r.After}
	if action == "create" {
		delete(sides, "before")
	}
	if action == "delete" {
		delete(sides, "after")
	}
	spec := services[r.Type]
	included := map[string]map[string]int64{"before": {}, "after": {}}
	var missing []string
	for _, comp := range spec.usage {
		priced := 0
		for which, v := range sides {
			_, supplied := c.usage[r.Address][which][comp.name]
			key, _, known := c.rateKey(r.Type, v, d)
			if _, rated := c.rates[key+"|"+comp.name]; supplied && known && rated {
				priced++
			}
		}
		if priced == len(sides) {
			for which := range sides {
				included[which][comp.name] = c.usage[r.Address][which][comp.name]
			}
			continue
		}
		missing = append(missing, comp.name)
	}
	return included, missing
}

func (c *Catalogue) componentSide(typ string, v input.Value, d defaults, usage map[string]int64) (*int64, string, bool) {
	key, region, ok := c.rateKey(typ, v, d)
	if !ok {
		return nil, region, false
	}
	spec := services[typ]
	total := new(big.Int)
	if spec.base.name != "" {
		q, ok := baseQuantity(v, spec.base)
		if !ok {
			return nil, region, false
		}
		rate, ok := c.rates[key+"|"+spec.base.name]
		if !ok {
			return nil, region, false
		}
		addProduct(total, rate, q)
	} else if len(usage) == 0 {
		return nil, region, false
	}
	names := make([]string, 0, len(usage))
	for name := range usage {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		rate, ok := c.rates[key+"|"+name]
		if !ok {
			return nil, region, false
		}
		addProduct(total, rate, usage[name])
	}
	n, ok := cents(total)
	if !ok {
		return nil, region, false
	}
	return n, region, len(usage) > 0
}

func onDemand(v input.Value) bool {
	for _, key := range extraEvidence["aws_instance"] {
		value := v.Field(key)
		s, isString := value.String()
		empty := value.Kind() == input.KindNull || (key == "instance_market_options" && value.Kind() == input.KindList && len(value.Items()) == 0) || (key != "instance_market_options" && isString && s == "")
		if !empty {
			return false
		}
	}
	return true
}
