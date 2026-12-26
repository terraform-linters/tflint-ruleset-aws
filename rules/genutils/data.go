package genutils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"time"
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

// Main is the main function of a generator that writes remote data to path as
// JSON. It passes generate the data that is committed there, or a zero value if
// there is none. It prints an error and exits without writing the file.
func Main[T any](path string, generate func(committed T) (T, error)) {
	if err := run(path, generate); err != nil {
		fmt.Fprintf(os.Stderr, "generating %s: %s\n", path, err)
		os.Exit(1)
	}
	fmt.Printf("Wrote %s\n", path)
}

func run[T any](path string, generate func(committed T) (T, error)) error {
	var committed T
	src, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(src, &committed)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("reading committed data: %w", err)
	}

	data, err := generate(committed)
	if err != nil {
		return err
	}

	src, err = json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, append(src, '\n'), 0644)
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
