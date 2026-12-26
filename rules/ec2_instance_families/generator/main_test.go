//go:build generators

package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

const familiesPage = `
<html><body>
<p>For example, <code class="code">r6i.32xlarge</code> is a current generation type.</p>
<table>
  <tr><th>Instance family</th><th>Available instance types</th></tr>
  <tr>
    <td>M4</td>
    <td><code class="code">m4.large</code> | <code class="code">m4.16xlarge</code></td>
  </tr>
  <tr><td>P3dn</td><td><code class="code">p3dn.24xlarge</code></td></tr>
  <tr><td>A1</td><td><code class="code"> a1.metal </code></td></tr>
</table>
</body></html>
`

func TestParseFamilies(t *testing.T) {
	families, err := parseFamilies(strings.NewReader(familiesPage))
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{"a1", "m4", "p3dn"}
	if got := slices.Sorted(maps.Keys(families)); !slices.Equal(got, expected) {
		t.Errorf("expected %v, got %v", expected, got)
	}
}
