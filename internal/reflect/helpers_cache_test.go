// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package reflect

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
)

type cacheTestStruct struct {
	Name string `tfsdk:"name"`
}

type cacheTestInvalidStruct struct {
	Name string
}

func TestGetStructTagsCache(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeOf(cacheTestStruct{})

	first, err := getStructTags(context.Background(), typ, path.Root("first"))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	second, err := getStructTags(context.Background(), typ, path.Root("second"))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Fatalf("expected cached tags to match: first %v, second %v", first, second)
	}

	firstPointer := reflect.ValueOf(first).Pointer()
	secondPointer := reflect.ValueOf(second).Pointer()

	if firstPointer != secondPointer {
		t.Fatalf("expected cached tags to reuse the same map: first %x, second %x", firstPointer, secondPointer)
	}
}

func TestGetStructTagsCacheSkipsErrors(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeOf(cacheTestInvalidStruct{})

	_, firstErr := getStructTags(context.Background(), typ, path.Root("first"))
	if firstErr == nil {
		t.Fatal("expected error for missing tfsdk tag")
	}

	_, secondErr := getStructTags(context.Background(), typ, path.Root("second"))
	if secondErr == nil {
		t.Fatal("expected error for missing tfsdk tag")
	}

	if firstErr.Error() == secondErr.Error() {
		t.Fatalf("expected path-specific errors to be recomputed, got identical errors: %s", firstErr)
	}
}
