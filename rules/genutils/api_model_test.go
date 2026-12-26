package genutils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMemberDocumentation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "model.json")
	model := `{"shapes": {"example#Message": {"members": {
		"Engine": {"traits": {"smithy.api#documentation": "<p>The engine.</p>"}},
		"Undocumented": {}
	}}}}`
	if err := os.WriteFile(path, []byte(model), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := MemberDocumentation(path, "example#Message", "Engine")
	if err != nil {
		t.Fatal(err)
	}
	if want := "<p>The engine.</p>"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}

	for _, tc := range []struct {
		name   string
		path   string
		shape  string
		member string
	}{
		{"missing file", path + ".missing", "example#Message", "Engine"},
		{"missing shape", path, "example#Other", "Engine"},
		{"missing member", path, "example#Message", "Other"},
		{"undocumented member", path, "example#Message", "Undocumented"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := MemberDocumentation(tc.path, tc.shape, tc.member); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
