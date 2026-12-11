package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os/exec"
	"regexp"
	"time"
)

var pricingArgument = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.@+-]{0,127}$`)

func runPriceQuery(args []string, env Env) int {
	fs := flag.NewFlagSet("tfviz price-query", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	service := fs.String("service-code", "", "AWS Pricing service code (required)")
	region := fs.String("product-region", "", "exact product regionCode filter")
	sku := fs.String("sku", "", "exact product SKU filter")
	profile := fs.String("profile", "", "optional AWS CLI credential profile")
	next := fs.String("next-token", "", "NextToken from the previous response")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return ExitOK
		}
		return ExitUnsupported
	}
	if fs.NArg() != 0 || !pricingArgument.MatchString(*service) || len(*next) > 8192 || (*profile != "" && !pricingArgument.MatchString(*profile)) {
		fmt.Fprintln(env.Stderr, "tfviz: invalid pricing query arguments; see price-query --help")
		return ExitUnsupported
	}
	type filter struct{ Type, Field, Value string }
	request := struct {
		ServiceCode   string
		FormatVersion string
		MaxResults    int
		Filters       []filter `json:",omitempty"`
		NextToken     string   `json:",omitempty"`
	}{ServiceCode: *service, FormatVersion: "aws_v1", MaxResults: 20, NextToken: *next}
	for _, f := range []filter{{"TERM_MATCH", "regionCode", *region}, {"TERM_MATCH", "sku", *sku}} {
		if f.Value == "" {
			continue
		}
		if !pricingArgument.MatchString(f.Value) {
			fmt.Fprintln(env.Stderr, "tfviz: invalid product region or SKU")
			return ExitUnsupported
		}
		request.Filters = append(request.Filters, f)
	}
	payload, _ := json.Marshal(request)
	// ponytail: one page per request; pass NextToken to continue.
	argv := []string{"pricing", "get-products", "--region", "us-east-1", "--no-paginate", "--no-cli-pager", "--no-cli-auto-prompt", "--output", "json", "--cli-input-json", string(payload)}
	if *profile != "" {
		argv = append(argv, "--profile", *profile)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "aws", argv...)
	cmd.Stdout = env.Stdout
	cmd.Stderr = env.Stderr // AWS CLI's own reason (credentials, access); no plan data reaches this command
	cmd.WaitDelay = time.Second
	if err := cmd.Run(); err != nil {
		switch {
		case errors.Is(err, exec.ErrNotFound):
			fmt.Fprintln(env.Stderr, "tfviz: price-query requires AWS CLI v2 on PATH")
		case ctx.Err() != nil:
			fmt.Fprintln(env.Stderr, "tfviz: AWS pricing query timed out")
		default:
			fmt.Fprintln(env.Stderr, "tfviz: AWS pricing query failed; check AWS CLI credentials, pricing:GetProducts permission, and query values")
		}
		return ExitFailure
	}
	return ExitOK
}
