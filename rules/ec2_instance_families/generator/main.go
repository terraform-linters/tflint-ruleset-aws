//go:build generators

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

const (
	page   = "https://docs.aws.amazon.com/ec2/latest/instancetypes/pg.html"
	output = "instance_families.json"
)

// retiredFamilies are previous generation families that the page does not list.
// AWS removes a family from the page after it stops offering it.
var retiredFamilies = []string{"c2", "cc2", "cg1", "cr1", "g2", "hi1", "hs1"}

// instanceType matches a type such as p3dn.24xlarge and captures its family.
var instanceType = regexp.MustCompile(`^([a-z][a-z0-9-]*)\.[a-z0-9-]+$`)

type instanceFamilies struct {
	PreviousGenerationFamilies []string `json:"previous_generation_families"`
}

func main() {
	resp, err := http.Get(page)
	if err != nil {
		panic(fmt.Sprintf("fetching %s: %s", page, err))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprintf("unexpected status %d fetching %s", resp.StatusCode, page))
	}

	families, err := parseFamilies(resp.Body)
	if err != nil {
		panic(fmt.Sprintf("parsing %s: %s", page, err))
	}
	if len(families) == 0 {
		panic(fmt.Sprintf("%s listed no instance types", page))
	}
	for _, family := range retiredFamilies {
		families[family] = true
	}

	committed, err := committedFamilies()
	if err != nil {
		panic(fmt.Sprintf("reading %s: %s", output, err))
	}
	if missing := missingFamilies(committed, families); len(missing) > 0 {
		panic(fmt.Sprintf(
			"%s no longer lists %s: add them to retiredFamilies if AWS retired them",
			page, strings.Join(missing, ", "),
		))
	}

	data, err := json.MarshalIndent(instanceFamilies{
		PreviousGenerationFamilies: slices.Sorted(maps.Keys(families)),
	}, "", "  ")
	if err != nil {
		panic(fmt.Sprintf("marshaling JSON: %s", err))
	}
	if err := os.WriteFile(output, append(data, '\n'), 0644); err != nil {
		panic(fmt.Sprintf("writing JSON: %s", err))
	}

	fmt.Printf("Wrote %d previous generation families to %s\n", len(families), output)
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

// committedFamilies reads the output of the previous run, or nothing if there
// is none.
func committedFamilies() ([]string, error) {
	raw, err := os.ReadFile(output)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var committed instanceFamilies
	err = json.Unmarshal(raw, &committed)

	return committed.PreviousGenerationFamilies, err
}

func missingFamilies(committed []string, generated map[string]bool) []string {
	var missing []string
	for _, family := range committed {
		if !generated[family] {
			missing = append(missing, family)
		}
	}

	return missing
}
