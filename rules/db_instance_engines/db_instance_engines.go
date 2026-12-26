//go:generate go run -tags generators ./generator

// Package db_instance_engines provides the engines that an Amazon RDS DB
// instance can run, such as postgres, generated from the RDS API model.
package db_instance_engines

import (
	_ "embed"
	"encoding/json"

	"github.com/terraform-linters/tflint-ruleset-aws/rules/stringset"
)

//go:embed engines.json
var enginesJSON []byte

var engines struct {
	All stringset.Set `json:"engines"`
}

func init() {
	if err := json.Unmarshal(enginesJSON, &engines); err != nil {
		panic(err)
	}
}

// Valid returns whether RDS accepts the given engine for a DB instance.
func Valid(engine string) bool {
	return engines.All[engine]
}
