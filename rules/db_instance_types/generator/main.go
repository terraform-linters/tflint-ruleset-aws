//go:build generators

package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/terraform-linters/tflint-ruleset-aws/rules/genutils"
	"github.com/terraform-linters/tflint-ruleset-aws/rules/pricelist"
)

const (
	instanceTypeColumn = "Instance Type"
	generationColumn   = "Current Generation"
	previousGeneration = "No"

	// instanceClassPrefix separates RDS DB instance classes from the other
	// instance types the offer prices.
	instanceClassPrefix = "db."

	// Every region prices hundreds of classes, so a result below this floor
	// indicates the offer file layout changed. RDS has only ever added classes,
	// so the floor sits just under the count at the time of writing.
	minInstanceClasses = 400
)

type instanceClasses struct {
	genutils.Timestamp
	InstanceClasses           []string `json:"instance_classes"`
	PreviousGenerationClasses []string `json:"previous_generation_classes"`
}

func main() {
	genutils.Main(genutils.JSON("instance_classes.json", generate))
}

func generate(instanceClasses) (instanceClasses, error) {
	products, err := pricelist.Distinct(pricelist.RDS, instanceTypeColumn, generationColumn)
	if err != nil {
		return instanceClasses{}, err
	}

	classes := map[string]bool{}
	previous := map[string]bool{}
	for _, product := range products {
		instanceClass := product.Get(instanceTypeColumn)
		if !strings.HasPrefix(instanceClass, instanceClassPrefix) {
			continue
		}

		classes[instanceClass] = true
		if product.Get(generationColumn) == previousGeneration {
			previous[instanceClass] = true
		}
	}

	if len(classes) < minInstanceClasses {
		return instanceClasses{}, fmt.Errorf(
			"found only %d instance classes, expected at least %d",
			len(classes), minInstanceClasses,
		)
	}
	if len(previous) == 0 {
		return instanceClasses{}, errors.New("found no previous generation classes")
	}

	return instanceClasses{
		Timestamp:                 genutils.Now(),
		InstanceClasses:           slices.Sorted(maps.Keys(classes)),
		PreviousGenerationClasses: slices.Sorted(maps.Keys(previous)),
	}, nil
}
