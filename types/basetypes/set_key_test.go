// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package basetypes

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
)

// stringWithMetadataType is a provider-defined type whose values compare by
// their underlying string while String() also renders unrelated metadata.
type stringWithMetadataType struct {
	StringType
}

func (t stringWithMetadataType) Equal(o attr.Type) bool {
	_, ok := o.(stringWithMetadataType)

	return ok
}

type stringWithMetadataValue struct {
	StringValue

	metadata string
}

func (v stringWithMetadataValue) Equal(o attr.Value) bool {
	other, ok := o.(stringWithMetadataValue)

	return ok && v.StringValue.Equal(other.StringValue)
}

func (v stringWithMetadataValue) String() string {
	return v.StringValue.String() + " (" + v.metadata + ")"
}

func (v stringWithMetadataValue) Type(_ context.Context) attr.Type {
	return stringWithMetadataType{}
}

func TestTypeCanBeStringKeyed(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		elementType attr.Type
		expected    bool
	}{
		"nil": {
			elementType: nil,
			expected:    false,
		},
		"string": {
			elementType: StringType{},
			expected:    true,
		},
		"bool": {
			elementType: BoolType{},
			expected:    true,
		},
		"int64": {
			elementType: Int64Type{},
			expected:    true,
		},
		"int32": {
			elementType: Int32Type{},
			expected:    true,
		},
		"number": {
			elementType: NumberType{},
			expected:    false,
		},
		"float32": {
			elementType: Float32Type{},
			expected:    false,
		},
		"float64": {
			elementType: Float64Type{},
			expected:    false,
		},
		"custom": {
			elementType: stringWithMetadataType{},
			expected:    false,
		},
		"list-of-custom": {
			elementType: ListType{ElemType: stringWithMetadataType{}},
			expected:    false,
		},
		"object-with-nested-float64": {
			elementType: ObjectType{
				AttrTypes: map[string]attr.Type{
					"string": StringType{},
					"number": Float64Type{},
				},
			},
			expected: false,
		},
		"object": {
			elementType: ObjectType{
				AttrTypes: map[string]attr.Type{
					"bool":   BoolType{},
					"string": StringType{},
				},
			},
			expected: true,
		},
		"list-of-object": {
			elementType: ListType{
				ElemType: ObjectType{
					AttrTypes: map[string]attr.Type{
						"string": StringType{},
					},
				},
			},
			expected: true,
		},
		"map-of-list": {
			elementType: MapType{
				ElemType: ListType{ElemType: StringType{}},
			},
			expected: true,
		},
		"tuple": {
			elementType: TupleType{
				ElemTypes: []attr.Type{StringType{}, BoolType{}},
			},
			expected: true,
		},
		"set": {
			elementType: SetType{ElemType: StringType{}},
			expected:    false,
		},
		"dynamic": {
			elementType: DynamicType{},
			expected:    false,
		},
		"object-with-nested-set": {
			elementType: ObjectType{
				AttrTypes: map[string]attr.Type{
					"string": StringType{},
					"set":    SetType{ElemType: StringType{}},
				},
			},
			expected: false,
		},
		"list-of-object-with-nested-set": {
			elementType: ListType{
				ElemType: ObjectType{
					AttrTypes: map[string]attr.Type{
						"set": SetType{ElemType: StringType{}},
					},
				},
			},
			expected: false,
		},
		"tuple-with-nested-dynamic": {
			elementType: TupleType{
				ElemTypes: []attr.Type{StringType{}, DynamicType{}},
			},
			expected: false,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := typeCanBeStringKeyed(testCase.elementType)

			if got != testCase.expected {
				t.Errorf("expected %t, got %t", testCase.expected, got)
			}
		})
	}
}
