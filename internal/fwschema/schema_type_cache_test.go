// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package fwschema_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/internal/fwschema"
	"github.com/hashicorp/terraform-plugin-framework/internal/testing/testschema"
)

func TestWithCachedType(t *testing.T) {
	t.Parallel()

	cached := fwschema.WithCachedType(testschema.Schema{})

	if cached == nil {
		t.Fatal("expected non-nil schema")
	}

	first := cached.Type()
	second := cached.Type()

	if !first.Equal(second) {
		t.Fatalf("expected cached type to be equal: %s != %s", first, second)
	}

	if again := fwschema.WithCachedType(cached); again != cached {
		t.Fatal("expected already wrapped schema to be returned as-is")
	}
}

func TestWithCachedTypeNil(t *testing.T) {
	t.Parallel()

	if got := fwschema.WithCachedType(nil); got != nil {
		t.Fatalf("expected nil schema, got %T", got)
	}
}
