// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package fwschema

import (
	"sync"

	"github.com/hashicorp/terraform-plugin-framework/attr"
)

// cachedTypeSchema wraps a Schema and caches its Type result.
//
// Schema implementations are expected to be immutable after they are returned
// from provider methods, so the cached type can be shared across requests.
type cachedTypeSchema struct {
	Schema

	once sync.Once
	typ  attr.Type
}

// Type returns the cached attribute type for the underlying schema.
func (s *cachedTypeSchema) Type() attr.Type {
	s.once.Do(func() {
		s.typ = s.Schema.Type()
	})

	return s.typ
}

// WithCachedType returns a Schema that caches the result of Type.
//
// The returned Schema forwards all other methods to the original Schema. If
// the given Schema is nil or already caches its type, it is returned as-is.
func WithCachedType(s Schema) Schema {
	if s == nil {
		return nil
	}

	if _, ok := s.(*cachedTypeSchema); ok {
		return s
	}

	return &cachedTypeSchema{Schema: s}
}
