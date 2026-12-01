// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package basetypes

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
)

// typeCanBeStringKeyed reports whether values of the given type can be grouped
// by their String() output as a stand-in for equality.
//
// Grouping is only sound when String() is equal for every pair of values that
// Equal reports as equal. attr.Value.String() makes no such promise in general,
// so only the built-in types known to keep it are accepted, recursively:
//
//   - Number, Float32 and Float64 are excluded because Equal treats -0 and 0 as
//     equal while String() keeps the sign.
//   - Sets are excluded because set equality ignores element order while
//     SetValue.String() renders elements in slice order.
//   - Dynamic and provider-defined types are excluded because their String()
//     output is not known to track Equal.
//
// Callers that get false must fall back to comparing values pairwise.
func typeCanBeStringKeyed(t attr.Type) bool {
	switch typ := t.(type) {
	case StringType, BoolType, Int64Type, Int32Type:
		return true
	case ListType:
		return typeCanBeStringKeyed(typ.ElemType)
	case MapType:
		return typeCanBeStringKeyed(typ.ElemType)
	case ObjectType:
		for _, attributeType := range typ.AttrTypes {
			if !typeCanBeStringKeyed(attributeType) {
				return false
			}
		}

		return true
	case TupleType:
		for _, elementType := range typ.ElemTypes {
			if !typeCanBeStringKeyed(elementType) {
				return false
			}
		}

		return true
	default:
		return false
	}
}
