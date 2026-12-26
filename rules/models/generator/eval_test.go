//go:build generators

package main

import (
	"fmt"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

func TestStringsToCtyList(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  int
	}{
		{
			name:  "empty slice",
			input: []string{},
			want:  0,
		},
		{
			name:  "single value",
			input: []string{"value"},
			want:  1,
		},
		{
			name:  "multiple values",
			input: []string{"a", "b", "c"},
			want:  3,
		},
		{
			name:  "uppercase values",
			input: []string{"GZIP", "NONE"},
			want:  2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := stringsToCtyList(tt.input)

			if !result.Type().IsListType() {
				t.Errorf("stringsToCtyList() returned non-list type: %v", result.Type())
			}

			if result.LengthInt() != tt.want {
				t.Errorf("stringsToCtyList() length = %d, want %d", result.LengthInt(), tt.want)
			}

			// Verify all elements are strings and match input
			i := 0
			for it := result.ElementIterator(); it.Next(); {
				_, val := it.Element()
				if val.Type() != cty.String {
					t.Errorf("stringsToCtyList() element %d is not a string", i)
				}
				if val.AsString() != tt.input[i] {
					t.Errorf("stringsToCtyList() element %d = %q, want %q", i, val.AsString(), tt.input[i])
				}
				i++
			}
		})
	}
}

func TestBuildEvalContext(t *testing.T) {
	shapes := map[string]interface{}{
		"com.example#TagKey":   map[string]interface{}{"type": "string"},
		"com.example#TagValue": map[string]interface{}{"type": "string"},
	}
	ctx := buildEvalContext(shapes)

	if ctx == nil {
		t.Fatal("buildEvalContext() returned nil")
	}

	if ctx.Functions == nil {
		t.Error("buildEvalContext() Functions map is nil")
	}

	if ctx.Variables == nil {
		t.Error("buildEvalContext() Variables map is nil")
	}

	// Check that expected functions are registered
	expectedFuncs := []string{"uppercase", "pascalcase", "replace", "ignorecase", "map"}
	for _, name := range expectedFuncs {
		if _, ok := ctx.Functions[name]; !ok {
			t.Errorf("buildEvalContext() missing function %q", name)
		}
	}

	// Check that shape names are populated as shape objects
	for _, shapeName := range []string{"TagKey", "TagValue"} {
		val, ok := ctx.Variables[shapeName]
		if !ok {
			t.Errorf("buildEvalContext() missing variable %q", shapeName)
			continue
		}
		if !val.Type().Equals(shapeType) {
			t.Errorf("variable %q has type %s, want shape object", shapeName, val.Type().FriendlyName())
			continue
		}
		if val.GetAttr("name").AsString() != shapeName {
			t.Errorf("variable %q name = %q, want %q", shapeName, val.GetAttr("name").AsString(), shapeName)
		}
	}
}

func TestPascalcaseTransform(t *testing.T) {
	ctx := buildEvalContext(nil)
	ctx.Variables["ExcessCapacityTerminationPolicy"] = makeShapeValue("ExcessCapacityTerminationPolicy", map[string]interface{}{
		"type": "string",
		"enum": []string{"default", "noTermination"},
	})

	result, err := ctx.Functions["pascalcase"].Call([]cty.Value{
		ctx.Variables["ExcessCapacityTerminationPolicy"],
	})
	if err != nil {
		t.Fatalf("pascalcase() failed: %v", err)
	}

	if !result.Type().Equals(shapeType) {
		t.Fatalf("pascalcase() returned %s, want shape object", result.Type().FriendlyName())
	}

	want := []string{"Default", "NoTermination"}
	enumVal := result.GetAttr("enum")
	got := make([]string, 0, enumVal.LengthInt())
	for it := enumVal.ElementIterator(); it.Next(); {
		_, val := it.Element()
		got = append(got, val.AsString())
	}

	if len(got) != len(want) {
		t.Fatalf("pascalcase() returned %d elements, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("pascalcase() element %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestTransformComposition(t *testing.T) {
	// Test that transforms can be composed: uppercase(replace(x, "-", "_"))
	ctx := buildEvalContext(nil)

	input := []string{"sse-kms", "sse-s3"}
	ctx.Variables["EncryptionModeValue"] = makeShapeValue("EncryptionModeValue", map[string]interface{}{
		"type": "string",
		"enum": input,
	})

	// This simulates the HCL expression: uppercase(replace(EncryptionModeValue, "-", "_"))
	replaceFunc := ctx.Functions["replace"]
	upperFunc := ctx.Functions["uppercase"]

	// First apply replace
	replaceResult, err := replaceFunc.Call([]cty.Value{
		ctx.Variables["EncryptionModeValue"],
		cty.StringVal("-"),
		cty.StringVal("_"),
	})
	if err != nil {
		t.Fatalf("replace() failed: %v", err)
	}

	// Verify intermediate result is a shape
	if !replaceResult.Type().Equals(shapeType) {
		t.Fatalf("replace() returned %s, want shape object", replaceResult.Type().FriendlyName())
	}

	// Then apply uppercase
	finalResult, err := upperFunc.Call([]cty.Value{replaceResult})
	if err != nil {
		t.Fatalf("uppercase() failed: %v", err)
	}

	// Verify final result is a shape
	if !finalResult.Type().Equals(shapeType) {
		t.Fatalf("uppercase() returned %s, want shape object", finalResult.Type().FriendlyName())
	}

	// Extract enum values from shape
	enumVal := finalResult.GetAttr("enum")
	want := []string{"SSE_KMS", "SSE_S3"}
	got := make([]string, 0, enumVal.LengthInt())
	for it := enumVal.ElementIterator(); it.Next(); {
		_, val := it.Element()
		got = append(got, val.AsString())
	}

	if len(got) != len(want) {
		t.Errorf("composition returned %d elements, want %d", len(got), len(want))
	}

	for i, v := range got {
		if v != want[i] {
			t.Errorf("composition element %d = %q, want %q", i, v, want[i])
		}
	}
}

// Example test to demonstrate usage
func Example_stringsToCtyList() {
	values := []string{"gzip", "none"}
	result := stringsToCtyList(values)

	for it := result.ElementIterator(); it.Next(); {
		_, val := it.Element()
		fmt.Println(val.AsString())
	}
	// Output:
	// gzip
	// none
}

func TestIgnoreCase(t *testing.T) {
	ctx := buildEvalContext(nil)
	ctx.Variables["EngineType"] = makeShapeValue("EngineType", map[string]interface{}{
		"type": "string",
		"enum": []string{"ACTIVEMQ", "RABBITMQ"},
	})

	cases := []struct {
		name       string
		expr       string
		ignoreCase bool
	}{
		{name: "plain shape", expr: "EngineType", ignoreCase: false},
		{name: "ignorecase shape", expr: "ignorecase(EngineType)", ignoreCase: true},
		{name: "transform after ignorecase", expr: `replace(ignorecase(EngineType), "MQ", "mq")`, ignoreCase: true},
		{name: "ignorecase after transform", expr: `ignorecase(replace(EngineType, "MQ", "mq"))`, ignoreCase: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expr, diags := hclsyntax.ParseExpression([]byte(tc.expr), "test.hcl", hcl.InitialPos)
			if diags.HasErrors() {
				t.Fatalf("parse: %v", diags)
			}
			result, diags := expr.Value(ctx)
			if diags.HasErrors() {
				t.Fatalf("eval: %v", diags)
			}

			meta, err := buildRuleMeta("aws_mq_broker", "engine_type", shapeToModel(result), nil)
			if err != nil {
				t.Fatal(err)
			}
			if meta.IgnoreCase != tc.ignoreCase {
				t.Errorf("IgnoreCase = %v, want %v", meta.IgnoreCase, tc.ignoreCase)
			}
			if len(meta.Enum) != 2 {
				t.Errorf("Enum = %v, want 2 values", meta.Enum)
			}
		})
	}
}
