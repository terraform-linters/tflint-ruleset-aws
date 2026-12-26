package genutils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/hashicorp/hcl/v2/hclsimple"
)

// Timestamp records when a generator read the data it wrote. Every generator
// that reads remote data embeds it, so that the maintenance workflow can tell
// an update to the data from a run that only moved the timestamp.
type Timestamp struct {
	UpdatedAt time.Time `json:"updated_at"`
}

// Now returns a Timestamp of the current time.
func Now() Timestamp {
	return Timestamp{UpdatedAt: time.Now().UTC()}
}

// JSON returns a generator that writes remote data to path. It passes generate
// the data that is committed there, or a zero value if there is none. An error
// leaves the file as it was.
func JSON[T any](path string, generate func(committed T) (T, error)) func() error {
	return func() error {
		committed, err := ReadJSON[T](path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}

		data, err := generate(committed)
		if err != nil {
			return fmt.Errorf("generating %s: %w", path, err)
		}

		src, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return fmt.Errorf("encoding %s: %w", path, err)
		}
		if err := os.WriteFile(path, append(src, '\n'), 0644); err != nil {
			return err
		}
		fmt.Printf("Wrote %s\n", path)

		return nil
	}
}

// ReadJSON decodes the JSON file at path.
func ReadJSON[T any](path string) (T, error) {
	var data T
	src, err := os.ReadFile(path)
	if err != nil {
		return data, err
	}
	if err := json.Unmarshal(src, &data); err != nil {
		return data, fmt.Errorf("decoding %s: %w", path, err)
	}

	return data, nil
}

// ReadHCL decodes each of the HCL files that match pattern.
func ReadHCL[T any](pattern string) ([]T, error) {
	paths, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	decoded := make([]T, len(paths))
	for i, path := range paths {
		if err := hclsimple.DecodeFile(path, nil, &decoded[i]); err != nil {
			return nil, err
		}
	}

	return decoded, nil
}

// Fetch returns the body of the page at url, which the caller closes.
func Fetch(url string) (io.ReadCloser, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("fetching %s: unexpected status %d", url, resp.StatusCode)
	}

	return resp.Body, nil
}

// Missing returns the committed values that this run did not generate.
func Missing(committed []string, generated map[string]bool) []string {
	var missing []string
	for _, value := range committed {
		if !generated[value] {
			missing = append(missing, value)
		}
	}

	return missing
}
