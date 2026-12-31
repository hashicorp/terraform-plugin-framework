// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package fwschema_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/internal/fwschema"
	"github.com/hashicorp/terraform-plugin-framework/internal/testing/testschema"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

type countingSchema struct {
	fwschema.Schema

	calls atomic.Int32
}

func (s *countingSchema) Type() attr.Type {
	s.calls.Add(1)

	return basetypes.ObjectType{}
}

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

func TestWithCachedTypeCallsUnderlyingTypeOnce(t *testing.T) {
	t.Parallel()

	underlying := &countingSchema{}
	cached := fwschema.WithCachedType(underlying)

	for range 10 {
		_ = cached.Type()
	}

	if got := underlying.calls.Load(); got != 1 {
		t.Fatalf("expected 1 underlying Type call, got %d", got)
	}
}

func TestWithCachedTypeConcurrent(t *testing.T) {
	t.Parallel()

	underlying := &countingSchema{}
	cached := fwschema.WithCachedType(underlying)

	var wg sync.WaitGroup

	for range 32 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			_ = cached.Type()
		}()
	}

	wg.Wait()

	if got := underlying.calls.Load(); got != 1 {
		t.Fatalf("expected 1 underlying Type call, got %d", got)
	}
}

func TestWithCachedTypeNil(t *testing.T) {
	t.Parallel()

	if got := fwschema.WithCachedType(nil); got != nil {
		t.Fatalf("expected nil schema, got %T", got)
	}
}
