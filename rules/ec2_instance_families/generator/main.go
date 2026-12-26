//go:build generators

package main

import (
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/terraform-linters/tflint-ruleset-aws/rules/genutils"
	"golang.org/x/net/html"
)

const page = "https://docs.aws.amazon.com/ec2/latest/instancetypes/pg.html"

// retiredFamilies are previous generation families that the page does not list.
// AWS removes a family from the page after it stops offering it.
var retiredFamilies = []string{"c2", "cc2", "cg1", "cr1", "g2", "hi1", "hs1"}

// instanceType matches a type such as p3dn.24xlarge and captures its family.
var instanceType = regexp.MustCompile(`^([a-z][a-z0-9-]*)\.[a-z0-9-]+$`)

type instanceFamilies struct {
	genutils.Timestamp
	PreviousGenerationFamilies []string `json:"previous_generation_families"`
}

func main() {
	genutils.Main(genutils.JSON("instance_families.json", generate))
}

func generate(committed instanceFamilies) (instanceFamilies, error) {
	body, err := genutils.Fetch(page)
	if err != nil {
		return instanceFamilies{}, err
	}
	defer body.Close()

	families, err := parseFamilies(body)
	if err != nil {
		return instanceFamilies{}, fmt.Errorf("parsing %s: %w", page, err)
	}
	if len(families) == 0 {
		return instanceFamilies{}, fmt.Errorf("%s listed no instance types", page)
	}
	for _, family := range retiredFamilies {
		families[family] = true
	}

	if missing := genutils.Missing(committed.PreviousGenerationFamilies, families); len(missing) > 0 {
		return instanceFamilies{}, fmt.Errorf(
			"%s no longer lists %s: add them to retiredFamilies if AWS retired them",
			page, strings.Join(missing, ", "),
		)
	}

	return instanceFamilies{
		Timestamp:                  genutils.Now(),
		PreviousGenerationFamilies: slices.Sorted(maps.Keys(families)),
	}, nil
}

// parseFamilies returns the families of the instance types in the tables of the
// page. The text around the tables also names current generation types.
func parseFamilies(r io.Reader) (map[string]bool, error) {
	document, err := html.Parse(r)
	if err != nil {
		return nil, err
	}

	families := map[string]bool{}
	for cell := range document.Descendants() {
		if cell.Type != html.ElementNode || cell.Data != "td" {
			continue
		}
		for node := range cell.Descendants() {
			if node.Type != html.TextNode {
				continue
			}
			if match := instanceType.FindStringSubmatch(strings.TrimSpace(node.Data)); match != nil {
				families[match[1]] = true
			}
		}
	}

	return families, nil
}
