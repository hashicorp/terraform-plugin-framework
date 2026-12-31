// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package basetypes

import (
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
)

func BenchmarkCollectionValues(b *testing.B) {
	for _, size := range []int{10, 100, 1000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			elements := make([]attr.Value, size)
			attributes := make(map[string]attr.Value, size)
			types := make(map[string]attr.Type, size)

			for i := range elements {
				key := "key_" + strconv.Itoa(i)
				elements[i] = NewInt64Value(int64(i))
				attributes[key] = elements[i]
				types[key] = Int64Type{}
			}

			set := NewSetValueMust(Int64Type{}, elements)
			m := NewMapValueMust(Int64Type{}, attributes)
			obj := NewObjectValueMust(types, attributes)

			b.Run("SetEqual", func(b *testing.B) {
				for b.Loop() {
					set.Equal(set)
				}
			})
			b.Run("MapString", func(b *testing.B) {
				for b.Loop() {
					m.String()
				}
			})
			b.Run("ObjectString", func(b *testing.B) {
				for b.Loop() {
					obj.String()
				}
			})
		})
	}
}
