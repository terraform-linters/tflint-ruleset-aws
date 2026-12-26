//go:generate go run -tags generators ./generator

// Package ec2_instance_families provides the instance families that Amazon EC2
// calls previous generation, such as m4, generated from the EC2 documentation.
package ec2_instance_families

import (
	_ "embed"
	"encoding/json"
	"strings"

	"github.com/terraform-linters/tflint-ruleset-aws/rules/stringset"
)

//go:embed instance_families.json
var instanceFamiliesJSON []byte

var instanceFamilies struct {
	PreviousGeneration stringset.Set `json:"previous_generation_families"`
}

func init() {
	if err := json.Unmarshal(instanceFamiliesJSON, &instanceFamilies); err != nil {
		panic(err)
	}
}

// PreviousGeneration returns whether the given instance type, such as m4.large,
// belongs to a previous generation family.
func PreviousGeneration(instanceType string) bool {
	family, _, _ := strings.Cut(instanceType, ".")

	return instanceFamilies.PreviousGeneration[family]
}
