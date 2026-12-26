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

// Fetch returns the body of the page at url, which the caller closes.
func Fetch(url string) io.ReadCloser {
	resp, err := http.Get(url)
	if err != nil {
		panic(fmt.Sprintf("fetching %s: %s", url, err))
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		panic(fmt.Sprintf("unexpected status %d fetching %s", resp.StatusCode, url))
	}

	return resp.Body
}

// ReadJSON reads the output of a generator's previous run, or returns a zero
// value if there is none.
func ReadJSON[T any](path string) T {
	var data T
	src, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return data
	}
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(src, &data); err != nil {
		panic(fmt.Sprintf("reading %s: %s", path, err))
	}

	return data
}

// WriteJSON writes a generator's output.
func WriteJSON(path string, data any) {
	src, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		panic(fmt.Sprintf("marshaling %s: %s", path, err))
	}
	if err := os.WriteFile(path, append(src, '\n'), 0644); err != nil {
		panic(err)
	}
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
