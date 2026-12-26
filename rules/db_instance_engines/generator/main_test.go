//go:build generators

package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

const documentation = `<p>The database engine to use, not <code>EngineVersion</code>.</p>
<p>Valid Values:</p>
<ul>
<li> <p> <code>aurora-mysql</code> (for Aurora MySQL DB instances)</p> </li>
<li> <p> <code>postgres</code> - see <code>EngineVersion</code> </p> </li>
</ul>`

func TestParseEngines(t *testing.T) {
	engines, err := parseEngines(documentation)
	if err != nil {
		t.Fatal(err)
	}

	got := slices.Sorted(maps.Keys(engines))
	if want := []string{"aurora-mysql", "postgres"}; !slices.Equal(got, want) {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestCombine(t *testing.T) {
	got, err := combine(instanceEngines{Engines: []string{"aurora", "postgres"}}, documentation)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"aurora", "aurora-mysql", "oracle-se", "oracle-se1", "postgres", "sqlserver-dev-se"}
	if !slices.Equal(got.Engines, want) {
		t.Errorf("expected %v, got %v", want, got.Engines)
	}

	if _, err := combine(instanceEngines{}, "<p>The database engine to use.</p>"); err == nil {
		t.Error("expected an error for documentation without engines")
	}

	_, err = combine(instanceEngines{Engines: []string{"mysql", "postgres"}}, documentation)
	if err == nil || !strings.Contains(err.Error(), "no longer lists mysql:") {
		t.Errorf("expected an error naming mysql, got %v", err)
	}
}
