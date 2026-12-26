//go:build generators

package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"strings"
	"time"

	"github.com/terraform-linters/tflint-ruleset-aws/rules/genutils"
	"golang.org/x/net/html"
)

type output struct {
	genutils.Timestamp
	Runtimes map[string]runtimeEntry `json:"runtimes"`
}

type runtimeEntry struct {
	EndOfSupportDate time.Time  `json:"end_of_support_date"`
	BlockCreateDate  *time.Time `json:"block_create_date,omitempty"`
	BlockUpdateDate  *time.Time `json:"block_update_date,omitempty"`
}

// pages list the runtimes. AWS documents runtimes past their deprecation date
// separately from the ones it still supports.
var pages = []string{
	"https://docs.aws.amazon.com/lambda/latest/dg/lambda-runtimes.html",
	"https://docs.aws.amazon.com/lambda/latest/dg/runtime-support-policy.html",
}

func main() {
	genutils.Main(genutils.JSON("deprecated_runtimes.json", generate))
}

func generate(output) (output, error) {
	entries := map[string]runtimeEntry{}
	for _, page := range pages {
		runtimes, err := fetchRuntimes(page)
		if err != nil {
			return output{}, err
		}
		maps.Copy(entries, runtimes)
	}

	return output{Timestamp: genutils.Now(), Runtimes: entries}, nil
}

// fetchRuntimes reads the runtimes listed on a page. A page without any means
// AWS moved its table, so it fails rather than dropping those runtimes.
func fetchRuntimes(url string) (map[string]runtimeEntry, error) {
	body, err := genutils.Fetch(url)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	entries, err := parseRuntimes(html.NewTokenizer(body))
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", url, err)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("no runtimes found on %s", url)
	}
	return entries, nil
}

func parseRuntimes(z *html.Tokenizer) (map[string]runtimeEntry, error) {
	entries := map[string]runtimeEntry{}
	var buf strings.Builder
	var cells []string
	isHeader := false
	const (
		scanning = iota
		inTable
		inCell
	)
	state := scanning

	for {
		switch z.Next() {
		case html.ErrorToken:
			if err := z.Err(); !errors.Is(err, io.EOF) {
				return nil, err
			}
			return entries, nil
		case html.StartTagToken:
			tn, _ := z.TagName()
			switch string(tn) {
			case "table":
				state = inTable
			case "tr":
				cells, isHeader = cells[:0], false
			case "th":
				isHeader = true
				fallthrough
			case "td":
				state = inCell
				buf.Reset()
			}
		case html.EndTagToken:
			tn, _ := z.TagName()
			switch string(tn) {
			case "th", "td":
				cells = append(cells, strings.TrimSpace(buf.String()))
				state = inTable
			case "tr":
				if !isHeader {
					id, entry, ok, err := parseRow(cells)
					if err != nil {
						return nil, err
					}
					if ok {
						entries[id] = entry
					}
				}
			case "table":
				state = scanning
			}
		case html.TextToken:
			if state == inCell {
				buf.Write(z.Text())
			}
		}
	}
}

func parseRow(cells []string) (string, runtimeEntry, bool, error) {
	if len(cells) < 6 {
		return "", runtimeEntry{}, false, nil
	}

	identifier := cells[1]
	if !isRuntimeIdentifier(identifier) {
		return "", runtimeEntry{}, false, nil
	}

	// The whole schedule is keyed on this column, so an unrecognized value is an
	// error rather than a silently dropped runtime.
	endOfSupport, scheduled, err := parseDateCell(cells[3])
	if err != nil {
		return "", runtimeEntry{}, false, fmt.Errorf("deprecation date of %s: %w", identifier, err)
	}
	// A runtime AWS has not scheduled for deprecation has no lifecycle to
	// record. Emitting it with a zero end of support date would report every
	// function using the runtime as having reached end of support.
	if !scheduled {
		return "", runtimeEntry{}, false, nil
	}

	return identifier, runtimeEntry{
		EndOfSupportDate: endOfSupport,
		BlockCreateDate:  parseBlockDate(cells[4]),
		BlockUpdateDate:  parseBlockDate(cells[5]),
	}, true, nil
}

func isRuntimeIdentifier(s string) bool {
	prefixes := []string{"nodejs", "python", "java", "dotnet", "ruby", "go1.", "provided"}
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// parseDateCell parses a date cell from the runtimes table. The values AWS
// uses to mean "no date announced" report scheduled=false. An unrecognized
// value means the table format changed and returns an error, leaving each
// column to decide what a parse failure there costs.
func parseDateCell(s string) (time.Time, bool, error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "N/A" || s == "–" || strings.Contains(s, "Not scheduled") {
		return time.Time{}, false, nil
	}
	t, err := time.Parse("Jan 2, 2006", s)
	if err != nil {
		return time.Time{}, false, err
	}
	return t, true, nil
}

// parseBlockDate parses one of the optional block columns. An unrecognized
// value is absent rather than fatal, costing the reported message some
// specificity where the same failure in the deprecation column would drop the
// runtime entirely.
func parseBlockDate(s string) *time.Time {
	date, scheduled, _ := parseDateCell(s)
	if !scheduled {
		return nil
	}
	return &date
}
