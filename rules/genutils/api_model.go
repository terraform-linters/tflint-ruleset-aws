package genutils

import (
	"encoding/json"
	"fmt"
	"os"
)

// MemberDocumentation returns the HTML documentation of a member of a shape in
// the API model at path. AWS lists the valid values of some members only there.
func MemberDocumentation(path, shape, member string) (string, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	var model struct {
		Shapes map[string]struct {
			Members map[string]struct {
				Traits struct {
					Documentation string `json:"smithy.api#documentation"`
				} `json:"traits"`
			} `json:"members"`
		} `json:"shapes"`
	}
	if err := json.Unmarshal(src, &model); err != nil {
		return "", fmt.Errorf("parsing %s: %w", path, err)
	}

	documentation := model.Shapes[shape].Members[member].Traits.Documentation
	if documentation == "" {
		return "", fmt.Errorf("no documentation for %s of %s in %s", member, shape, path)
	}

	return documentation, nil
}
