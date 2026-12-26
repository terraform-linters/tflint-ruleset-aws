//go:build generators

package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/terraform-linters/tflint-ruleset-aws/rules/genutils"
	"golang.org/x/net/html"
)

const (
	// apiModel is in the api-models-aws submodule, which sits under rules/models.
	apiModel = "../models/api-models-aws/models/rds/service/2014-10-31/rds-2014-10-31.json"

	// The model has no enum of engines. It lists them in the documentation of
	// this member.
	engineShape  = "com.amazonaws.rds#CreateDBInstanceMessage"
	engineMember = "Engine"
)

// unlistedEngines are engines that the API model does not list.
var unlistedEngines = []string{
	// Retired
	"aurora",
	"oracle-se",
	"oracle-se1",

	// https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/sqlserver-dev-edition.html
	"sqlserver-dev-se",
}

// instanceEngines has no timestamp because the submodule pins its source, so
// the output only changes with the data.
type instanceEngines struct {
	Engines []string `json:"engines"`
}

func main() {
	genutils.Main(genutils.JSON("engines.json", generate))
}

func generate(committed instanceEngines) (instanceEngines, error) {
	documentation, err := genutils.MemberDocumentation(apiModel, engineShape, engineMember)
	if err != nil {
		return instanceEngines{}, err
	}

	return combine(committed, documentation)
}

// combine returns the engines in the documentation and the unlisted ones.
func combine(committed instanceEngines, documentation string) (instanceEngines, error) {
	engines, err := parseEngines(documentation)
	if err != nil {
		return instanceEngines{}, fmt.Errorf("parsing the documentation of %s: %w", engineMember, err)
	}
	if len(engines) == 0 {
		return instanceEngines{}, fmt.Errorf("the documentation of %s listed no engines", engineMember)
	}
	for _, engine := range unlistedEngines {
		engines[engine] = true
	}

	if missing := genutils.Missing(committed.Engines, engines); len(missing) > 0 {
		return instanceEngines{}, fmt.Errorf(
			"the API model no longer lists %s: add them to unlistedEngines if AWS retired them",
			strings.Join(missing, ", "),
		)
	}

	return instanceEngines{Engines: slices.Sorted(maps.Keys(engines))}, nil
}

// parseEngines returns the engine that each list item names in its first code
// element. Any text after it describes the engine.
func parseEngines(documentation string) (map[string]bool, error) {
	document, err := html.Parse(strings.NewReader(documentation))
	if err != nil {
		return nil, err
	}

	engines := map[string]bool{}
	for item := range document.Descendants() {
		if item.Type != html.ElementNode || item.Data != "li" {
			continue
		}
		for node := range item.Descendants() {
			if node.Type == html.TextNode && node.Parent.Data == "code" {
				engines[strings.TrimSpace(node.Data)] = true
				break
			}
		}
	}

	return engines, nil
}
