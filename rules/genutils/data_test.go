package genutils

import (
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

	if got := ReadJSON[output](path); !got.UpdatedAt.IsZero() || got.Values != nil {
		t.Errorf("expected a zero value before the first run, got %v", got)
	}

	written := output{Timestamp: Now(), Values: []string{"a", "b"}}
	WriteJSON(path, written)

	got := ReadJSON[output](path)
	if !got.UpdatedAt.Equal(written.UpdatedAt) {
		t.Errorf("expected timestamp %s, got %s", written.UpdatedAt, got.UpdatedAt)
	}
	if !slices.Equal(got.Values, written.Values) {
		t.Errorf("expected %v, got %v", written.Values, got.Values)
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
