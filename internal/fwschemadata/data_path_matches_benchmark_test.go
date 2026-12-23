// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package fwschemadata_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/hashicorp/terraform-plugin-framework/internal/fwschemadata"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// BenchmarkDataPathMatches matches one path in a schema with nested attributes
// of the given depth, each level holding four nested attributes.
func BenchmarkDataPathMatches(b *testing.B) {
	for _, depth := range []int{2, 4, 6} {
		b.Run(fmt.Sprintf("depth-%d", depth), func(b *testing.B) {
			var nested func(level int) map[string]schema.Attribute
			nested = func(level int) map[string]schema.Attribute {
				attrs := map[string]schema.Attribute{"leaf": schema.StringAttribute{Optional: true}}
				if level == 0 {
					return attrs
				}
				for i := range 4 {
					attrs[fmt.Sprintf("n%d", i)] = schema.SingleNestedAttribute{Optional: true, Attributes: nested(level - 1)}
				}
				return attrs
			}

			ctx := context.Background()
			testSchema := schema.Schema{Attributes: nested(depth)}

			var value func(typ tftypes.Object) tftypes.Value
			value = func(typ tftypes.Object) tftypes.Value {
				vals := make(map[string]tftypes.Value, len(typ.AttributeTypes))
				for name, attrType := range typ.AttributeTypes {
					vals[name] = tftypes.NewValue(attrType, nil)
				}
				if next, ok := typ.AttributeTypes["n0"].(tftypes.Object); ok {
					vals["n0"] = value(next)
				}
				return tftypes.NewValue(typ, vals)
			}

			expr := path.MatchRoot("n0")
			for range depth - 1 {
				expr = expr.AtName("n0")
			}
			expr = expr.AtName("leaf")

			data := fwschemadata.Data{
				Schema:         testSchema,
				TerraformValue: value(testSchema.Type().TerraformType(ctx).(tftypes.Object)),
			}

			b.ReportAllocs()
			for b.Loop() {
				if _, diags := data.PathMatches(ctx, expr); diags.HasError() {
					b.Fatal(diags)
				}
			}
		})
	}
}
