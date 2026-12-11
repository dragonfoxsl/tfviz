package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPriceQuery(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "aws"), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	got := run(t, nil, "price-query", "--service-code", "AmazonEC2", "--product-region", "us-west-2", "--profile", "review", "--sku", "EXAMPLE")
	for _, want := range []string{"pricing\nget-products\n", "--no-paginate\n", "--profile\nreview\n", `"Field":"regionCode","Value":"us-west-2"`, `"Field":"sku","Value":"EXAMPLE"`} {
		if got.code != ExitOK || !strings.Contains(got.stdout, want) {
			t.Fatalf("missing %q: %+v", want, got)
		}
	}
	if got := run(t, nil, "price-query", "--service-code", "AmazonEC2", "--offline"); got.code != ExitUnsupported || got.stdout != "" {
		t.Fatalf("offline must not run aws: %+v", got)
	}
}

func TestPriceQueryFailures(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if got := run(t, nil, "price-query", "--service-code", "AmazonEC2"); got.code != ExitFailure || !strings.Contains(got.stderr, "requires AWS CLI v2") {
		t.Fatalf("missing aws: %+v", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "aws"), []byte("#!/bin/sh\necho 'Unable to locate credentials' >&2\nexit 255\n"), 0700); err != nil {
		t.Fatal(err)
	}
	got := run(t, nil, "price-query", "--service-code", "AmazonEC2")
	if got.code != ExitFailure || got.stdout != "" || !strings.Contains(got.stderr, "Unable to locate credentials") || !strings.Contains(got.stderr, "AWS pricing query failed") {
		t.Fatalf("failing aws: %+v", got)
	}
}
