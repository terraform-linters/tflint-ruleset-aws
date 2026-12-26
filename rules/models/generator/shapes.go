//go:build generators

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// smithyShape represents a Smithy model shape definition.
type smithyShape struct {
	Type    string                  `json:"type"`
	Traits  map[string]interface{}  `json:"traits,omitempty"`
	Members map[string]smithyMember `json:"members,omitempty"`
}

// smithyMember represents a member of a Smithy shape.
type smithyMember struct {
	Target string                 `json:"target,omitempty"`
	Traits map[string]interface{} `json:"traits,omitempty"`
}

// smithyLengthTrait represents the smithy.api#length trait.
type smithyLengthTrait struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
}

// smithyEnumItem represents an enum value in smithy.api#enum trait.
type smithyEnumItem struct {
	Value string `json:"value"`
	Name  string `json:"name,omitempty"`
}

// findShape locates a shape in Smithy format with namespace-qualified lookup
func findShape(shapes map[string]interface{}, shapeName string) map[string]interface{} {
	raw := findRawShape(shapes, shapeName)
	if raw == nil {
		return nil
	}
	return convertSmithyShape(raw)
}

// findRawShape locates a shape without converting it (needed for traversal)
func findRawShape(shapes map[string]interface{}, shapeName string) map[string]interface{} {
	// Try with service namespace qualification (Smithy format)
	serviceNamespace := extractServiceNamespace(shapes)
	if serviceNamespace != "" {
		qualifiedName := fmt.Sprintf("%s#%s", serviceNamespace, shapeName)
		if shape, ok := shapes[qualifiedName]; ok {
			if shapeMap, ok := shape.(map[string]interface{}); ok {
				return shapeMap
			}
		}
	}

	// Fallback to direct lookup (legacy format or unqualified shapes)
	if shape, ok := shapes[shapeName]; ok {
		if shapeMap, ok := shape.(map[string]interface{}); ok {
			return shapeMap
		}
	}

	return nil
}

// extractShapeName extracts the simple name from a fully qualified shape reference.
// e.g., "com.amazonaws.ecs#TagKey" -> "TagKey"
func extractShapeName(qualifiedName string) string {
	if idx := strings.LastIndex(qualifiedName, "#"); idx >= 0 {
		return qualifiedName[idx+1:]
	}
	return qualifiedName
}

// getTarget extracts the target shape name from a Smithy member reference.
func getTarget(ref map[string]interface{}) string {
	if ref == nil {
		return ""
	}
	target, _ := ref["target"].(string)
	return extractShapeName(target)
}

// traverseToMapConstraints traverses Smithy shapes to find key/value constraints.
// Only Smithy map types have explicit key/value - structures require configuration.
func traverseToMapConstraints(shapes map[string]interface{}, shapeName string) (keyModel, valueModel map[string]interface{}) {
	raw := findRawShape(shapes, shapeName)
	if raw == nil {
		return nil, nil
	}

	shapeType, _ := raw["type"].(string)

	switch shapeType {
	case "map":
		// Smithy map types have explicit "key" and "value" fields per the spec
		keyRef, _ := raw["key"].(map[string]interface{})
		valueRef, _ := raw["value"].(map[string]interface{})
		return resolveStringPair(shapes, getTarget(keyRef), getTarget(valueRef))

	case "list":
		// Recurse into list member
		memberRef, _ := raw["member"].(map[string]interface{})
		if target := getTarget(memberRef); target != "" {
			return traverseToMapConstraints(shapes, target)
		}
	}

	// Structures and other types: no automatic key/value inference
	return nil, nil
}

// resolveStringPair resolves two shape names to their models,
// returning nil if either is missing or not a string type.
func resolveStringPair(shapes map[string]interface{}, firstName, secondName string) (map[string]interface{}, map[string]interface{}) {
	if firstName == "" || secondName == "" {
		return nil, nil
	}
	first := findShape(shapes, firstName)
	second := findShape(shapes, secondName)
	if first == nil || second == nil {
		return nil, nil
	}
	if first["type"] != "string" || second["type"] != "string" {
		return nil, nil
	}
	return first, second
}

var namespaceWarned bool

// extractServiceNamespace extracts the namespace from the Smithy service definition.
func extractServiceNamespace(shapes map[string]interface{}) string {
	for shapeName, shape := range shapes {
		if shapeMap, ok := shape.(map[string]interface{}); ok {
			if shapeType, ok := shapeMap["type"].(string); ok && shapeType == "service" {
				if parts := strings.Split(shapeName, "#"); len(parts) == 2 {
					return parts[0]
				}
			}
		}
	}
	if !namespaceWarned {
		fmt.Fprintf(os.Stderr, "Warning: no service shape found, namespace-qualified lookups will not work\n")
		namespaceWarned = true
	}
	return ""
}

// convertSmithyShape converts Smithy model format to internal format.
// Smithy uses traits for metadata while our internal format uses direct fields.
func convertSmithyShape(rawShape map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	// Parse the raw shape into typed struct
	shapeBytes, err := json.Marshal(rawShape)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to marshal shape: %v\n", err)
		return nil
	}

	var shape smithyShape
	if err := json.Unmarshal(shapeBytes, &shape); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to unmarshal shape: %v\n", err)
		return nil
	}

	result["type"] = shape.Type

	// Extract length constraints from traits
	if lengthData, ok := shape.Traits["smithy.api#length"]; ok {
		lengthBytes, err := json.Marshal(lengthData)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to marshal length trait: %v\n", err)
		}
		var length smithyLengthTrait
		if err := json.Unmarshal(lengthBytes, &length); err == nil {
			if length.Min != nil {
				result["min"] = *length.Min
			}
			if length.Max != nil {
				result["max"] = *length.Max
			}
		} else {
			fmt.Fprintf(os.Stderr, "Warning: failed to parse length trait: %v\n", err)
		}
	}

	// Extract pattern constraint
	if pattern, ok := shape.Traits["smithy.api#pattern"].(string); ok {
		result["pattern"] = pattern
	}

	// Extract enum as trait (older Smithy style)
	if enumData, ok := shape.Traits["smithy.api#enum"]; ok {
		enumBytes, err := json.Marshal(enumData)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to marshal enum trait: %v\n", err)
		}
		var enumItems []smithyEnumItem
		if err := json.Unmarshal(enumBytes, &enumItems); err == nil {
			enumValues := make([]string, 0, len(enumItems))
			for _, item := range enumItems {
				enumValues = append(enumValues, item.Value)
			}
			sort.Strings(enumValues)
			result["enum"] = enumValues
		} else {
			fmt.Fprintf(os.Stderr, "Warning: failed to parse enum trait: %v\n", err)
		}
	}

	// Handle enum as type (newer Smithy style: type="enum" with members)
	if shape.Type == "enum" && len(shape.Members) > 0 {
		memberNames := make([]string, 0, len(shape.Members))
		for memberName := range shape.Members {
			memberNames = append(memberNames, memberName)
		}
		sort.Strings(memberNames)

		enumValues := make([]string, 0, len(memberNames))
		for _, memberName := range memberNames {
			member := shape.Members[memberName]
			enumValue := memberName

			// Check for explicit enumValue in member traits
			if enumValueData, ok := member.Traits["smithy.api#enumValue"]; ok {
				if enumValueStr, ok := enumValueData.(string); ok {
					enumValue = enumValueStr
				}
			}
			enumValues = append(enumValues, enumValue)
		}

		result["enum"] = enumValues
		result["type"] = "string" // Normalize enum type to string
	}

	return result
}
