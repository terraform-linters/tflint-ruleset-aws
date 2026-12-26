package genutils

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestJSON(t *testing.T) {
	type output struct {
		Timestamp
		Values []string `json:"values"`
	}
	path := filepath.Join(t.TempDir(), "output.json")

	var committed [][]string
	generate := func(previous output) (output, error) {
		committed = append(committed, previous.Values)
		return output{Timestamp: Now(), Values: append(previous.Values, "a")}, nil
	}
	for range 2 {
		if err := JSON(path, generate)(); err != nil {
			t.Fatal(err)
		}
	}
	if len(committed[0]) != 0 || !slices.Equal(committed[1], []string{"a"}) {
		t.Errorf("expected no committed data and then the first run's, got %v", committed)
	}

	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	failure := errors.New("failure")
	err = JSON(path, func(output) (output, error) { return output{}, failure })()
	if !errors.Is(err, failure) {
		t.Errorf("expected the generator's error, got %v", err)
	}
	if after, _ := os.ReadFile(path); !slices.Equal(before, after) {
		t.Errorf("expected a failed run to keep the file, got %s", after)
	}

	if err := os.WriteFile(path, []byte("{"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := JSON(path, generate)(); err == nil {
		t.Error("expected an error for invalid committed data")
	}
}

func TestFetchUnexpectedStatus(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	if _, err := Fetch(server.URL); err == nil {
		t.Error("expected an error for a missing page")
	}
}

func TestMissing(t *testing.T) {
	generated := map[string]bool{"m4": true, "t1": true}

	if got := Missing([]string{"m4"}, generated); len(got) != 0 {
		t.Errorf("expected nothing missing, got %v", got)
	}
	if got := Missing([]string{"g3", "m4", "r4"}, generated); !slices.Equal(got, []string{"g3", "r4"}) {
		t.Errorf("expected g3 and r4, got %v", got)
	}
}
