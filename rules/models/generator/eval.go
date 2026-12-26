//go:build generators

package main

import (
	"fmt"

	hcl "github.com/hashicorp/hcl/v2"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
	"github.com/zclconf/go-cty/cty/function/stdlib"
)

// stringsToCtyList converts a slice of strings to a cty list value
func stringsToCtyList(values []string) cty.Value {
	if len(values) == 0 {
		return cty.ListValEmpty(cty.String)
	}
	ctyValues := make([]cty.Value, 0, len(values))
	for _, v := range values {
		ctyValues = append(ctyValues, cty.StringVal(v))
	}
	return cty.ListVal(ctyValues)
}

// HCL Transform System
// ====================
//
// The generator uses HCL expression evaluation with shape objects as variables.
// Each Smithy shape becomes a rich cty object containing all constraint info.
//
// Shape Object Fields:
//   - name: string - The shape name
//   - type: string - The shape type (e.g., "string", "list")
//   - pattern: string - Regex pattern constraint
//   - min: number - Minimum length constraint
//   - max: number - Maximum length constraint
//   - enum: list(string) - Allowed enum values
//   - ignore_case: bool - Whether enum values match case-insensitively
//
// Available Functions:
//   - uppercase(shape) - Transforms enum values to uppercase
//   - pascalcase(shape) - Converts camelCase enum values to PascalCase
//   - replace(shape, old, new) - Replaces substrings in enum values
//   - ignorecase(shape) - Matches enum values case-insensitively
//   - map(items, key, value) - Combines three shapes for map validation
//
// Usage Examples in mappings/*.hcl:
//   compression_type = uppercase(CompressionTypeValue)
//     -> Transforms shape's enum values to uppercase
//
//   encryption_mode = uppercase(replace(EncryptionModeValue, "-", "_"))
//     -> Chains transforms on shape's enum values
//
//   termination_policy = pascalcase(ExcessCapacityTerminationPolicy)
//     -> Converts "default" and "noTermination" to "Default" and "NoTermination"
//
//   engine_type = ignorecase(EngineType)
//     -> Accepts enum values in any case
//
//   tags = map(TagList, TagKey, TagValue)
//     -> Combines constraints from three shapes for tag validation

// shapeType is the cty object type for shape variables.
// Shapes are rich objects containing all their constraint information.
var shapeType = cty.Object(map[string]cty.Type{
	"name":        cty.String,
	"type":        cty.String,
	"pattern":     cty.String,
	"min":         cty.Number,
	"max":         cty.Number,
	"enum":        cty.List(cty.String),
	"ignore_case": cty.Bool,
})

// mapResultType is the cty object type returned by the map function.
// Composes three shape objects for items, key, and value constraints.
var mapResultType = cty.Object(map[string]cty.Type{
	"items": shapeType,
	"key":   shapeType,
	"value": shapeType,
})

// buildEvalContext creates an HCL evaluation context with transform functions
// and shape variables. Each shape becomes a rich object with all its constraints.
func buildEvalContext(shapes map[string]interface{}) *hcl.EvalContext {
	variables := make(map[string]cty.Value)

	// Special value to skip validation
	variables["any"] = makeShapeValue("any", nil)

	// Populate shapes as rich objects
	for qualifiedName := range shapes {
		name := extractShapeName(qualifiedName)
		if name != "" {
			model := findShape(shapes, name)
			variables[name] = makeShapeValue(name, model)
		}
	}

	return &hcl.EvalContext{
		Functions: map[string]function.Function{
			"uppercase":  makeShapeTransformFunction(stdlib.UpperFunc),
			"pascalcase": makeShapeTransformFunction(stdlib.TitleFunc),
			"replace":    makeShapeTransformFunction(stdlib.ReplaceFunc),
			"ignorecase": makeIgnoreCaseFunction(),
			"map":        makeMapFunction(),
		},
		Variables: variables,
	}
}

// makeShapeValue creates a cty shape object from a model
func makeShapeValue(name string, model map[string]interface{}) cty.Value {
	typeStr := ""
	pattern := ""
	min := int64(0)
	max := int64(0)
	enumList := cty.ListValEmpty(cty.String)

	if model != nil {
		if t, ok := model["type"].(string); ok {
			typeStr = t
		}
		pattern = fetchString(model, "pattern")
		min = int64(fetchNumber(model, "min"))
		max = int64(fetchNumber(model, "max"))

		if enums := fetchStrings(model, "enum"); len(enums) > 0 {
			vals := make([]cty.Value, len(enums))
			for i, e := range enums {
				vals[i] = cty.StringVal(e)
			}
			enumList = cty.ListVal(vals)
		}
	}

	return cty.ObjectVal(map[string]cty.Value{
		"name":        cty.StringVal(name),
		"type":        cty.StringVal(typeStr),
		"pattern":     cty.StringVal(pattern),
		"min":         cty.NumberIntVal(min),
		"max":         cty.NumberIntVal(max),
		"enum":        enumList,
		"ignore_case": cty.False,
	})
}

// shapeToModel converts a cty shape object back to a model map for existing code paths
func shapeToModel(shape cty.Value) map[string]interface{} {
	model := make(map[string]interface{})

	model["type"] = shape.GetAttr("type").AsString()

	if pattern := shape.GetAttr("pattern").AsString(); pattern != "" {
		model["pattern"] = pattern
	}

	minVal := shape.GetAttr("min")
	if bf := minVal.AsBigFloat(); bf.Sign() > 0 {
		f, _ := bf.Float64()
		model["min"] = f
	}

	maxVal := shape.GetAttr("max")
	if bf := maxVal.AsBigFloat(); bf.Sign() > 0 {
		f, _ := bf.Float64()
		model["max"] = f
	}

	enumVal := shape.GetAttr("enum")
	if enumVal.LengthInt() > 0 {
		enums := make([]string, 0, enumVal.LengthInt())
		for it := enumVal.ElementIterator(); it.Next(); {
			_, v := it.Element()
			enums = append(enums, v.AsString())
		}
		model["enum"] = enums
	}

	if shape.GetAttr("ignore_case").True() {
		model["ignore_case"] = true
	}

	return model
}

// makeShapeTransformFunction wraps a string transform to work on shape objects.
// It transforms the enum values and returns a new shape with transformed enums.
func makeShapeTransformFunction(strFunc function.Function) function.Function {
	return function.New(&function.Spec{
		VarParam: &function.Parameter{
			Name: "args",
			Type: cty.DynamicPseudoType,
		},
		Type: func(args []cty.Value) (cty.Type, error) {
			if len(args) == 0 {
				return cty.NilType, fmt.Errorf("expected at least one argument")
			}
			// If first arg is a shape, return a shape
			if args[0].Type().Equals(shapeType) {
				return shapeType, nil
			}
			// Otherwise return list of strings (for backwards compatibility)
			return cty.List(cty.String), nil
		},
		Impl: func(args []cty.Value, retType cty.Type) (cty.Value, error) {
			if len(args) == 0 {
				return cty.NilVal, fmt.Errorf("expected at least one argument")
			}

			// If first arg is a shape object, transform its enum values
			if args[0].Type().Equals(shapeType) {
				shape := args[0]
				enumVal := shape.GetAttr("enum")

				// If no enum values, return shape unchanged
				if enumVal.LengthInt() == 0 {
					return shape, nil
				}

				// Transform each enum value
				var results []cty.Value
				for it := enumVal.ElementIterator(); it.Next(); {
					_, val := it.Element()
					transformArgs := make([]cty.Value, len(args))
					transformArgs[0] = val
					copy(transformArgs[1:], args[1:])

					result, err := strFunc.Call(transformArgs)
					if err != nil {
						return cty.NilVal, err
					}
					results = append(results, result)
				}

				// Return new shape with transformed enums
				return cty.ObjectVal(map[string]cty.Value{
					"name":        shape.GetAttr("name"),
					"type":        shape.GetAttr("type"),
					"pattern":     shape.GetAttr("pattern"),
					"min":         shape.GetAttr("min"),
					"max":         shape.GetAttr("max"),
					"enum":        cty.ListVal(results),
					"ignore_case": shape.GetAttr("ignore_case"),
				}), nil
			}

			// Legacy path: first arg is a list of strings
			if !args[0].Type().IsListType() {
				return cty.NilVal, fmt.Errorf("first argument must be a shape or list")
			}

			if args[0].LengthInt() == 0 {
				return cty.ListValEmpty(cty.String), nil
			}

			var results []cty.Value
			for it := args[0].ElementIterator(); it.Next(); {
				_, val := it.Element()
				elementArgs := make([]cty.Value, len(args))
				elementArgs[0] = val
				copy(elementArgs[1:], args[1:])

				result, err := strFunc.Call(elementArgs)
				if err != nil {
					return cty.NilVal, err
				}
				results = append(results, result)
			}
			return cty.ListVal(results), nil
		},
	})
}

// makeMapFunction creates the map(items, key, value) function.
// It takes three shape objects and wraps them into a map result.
func makeMapFunction() function.Function {
	return function.New(&function.Spec{
		Params: []function.Parameter{
			{Name: "items", Type: shapeType},
			{Name: "key", Type: shapeType},
			{Name: "value", Type: shapeType},
		},
		Type: function.StaticReturnType(mapResultType),
		Impl: func(args []cty.Value, retType cty.Type) (cty.Value, error) {
			return cty.ObjectVal(map[string]cty.Value{
				"items": args[0],
				"key":   args[1],
				"value": args[2],
			}), nil
		},
	})
}

// makeIgnoreCaseFunction creates the ignorecase(shape) function, which marks
// a shape's enum values as matching case-insensitively.
func makeIgnoreCaseFunction() function.Function {
	return function.New(&function.Spec{
		Params: []function.Parameter{
			{Name: "shape", Type: shapeType},
		},
		Type: function.StaticReturnType(shapeType),
		Impl: func(args []cty.Value, retType cty.Type) (cty.Value, error) {
			attrs := args[0].AsValueMap()
			attrs["ignore_case"] = cty.True
			return cty.ObjectVal(attrs), nil
		},
	})
}
