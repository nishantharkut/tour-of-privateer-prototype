// Package site turns the tour pages and a recorded tourcheck run into a static website.
package site

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

// Run is one recorded tourcheck run.
type Run struct {
	Started time.Time `json:"started"`
	Results []Result  `json:"results"`
}

// Result is what happened to one tour:run block.
type Result struct {
	Path    string  `json:"path"`
	Line    int     `json:"line"`
	OK      bool    `json:"ok"`
	Skipped string  `json:"skipped,omitempty"`
	Error   string  `json:"error,omitempty"`
	Seconds float64 `json:"seconds"`
	Output  string  `json:"output,omitempty"`
	Checks  []Check `json:"checks,omitempty"`
}

// Check is one expected line and whether the output had it.
type Check struct {
	Text string `json:"text"`
	OK   bool   `json:"ok"`
}

// Passed reports whether the command and every expected line passed.
func (r Result) Passed() bool {
	for _, c := range r.Checks {
		if !c.OK {
			return false
		}
	}
	return r.OK
}

const maxLines = 30

var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// clean removes secrets, terminal codes and the temporary workspace path, and keeps the last lines.
func clean(text, root string, secrets []string) string {
	for _, secret := range secrets {
		text = strings.ReplaceAll(text, secret, "[hidden]")
	}
	text = ansi.ReplaceAllString(text, "")
	if root != "" {
		text = strings.ReplaceAll(text, root+"/home", "/home/you")
		text = strings.ReplaceAll(text, root+"/work", ".")
		text = strings.ReplaceAll(text, root, "/tmp/tour")
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for i, line := range lines {
		// A carriage return redraws the line, so only the final state was visible.
		lines[i] = line[strings.LastIndex(strings.TrimRight(line, "\r"), "\r")+1:]
	}
	if cut := len(lines) - maxLines; cut > 0 {
		lines = append([]string{fmt.Sprintf("... %d earlier lines not shown", cut)}, lines[cut:]...)
	}
	return strings.Join(lines, "\n")
}

// Save writes the run as JSON after cleaning every output.
func (r Run) Save(path, root string, secrets []string) error {
	for i := range r.Results {
		r.Results[i].Output = clean(r.Results[i].Output, root, secrets)
		r.Results[i].Error = clean(r.Results[i].Error, root, secrets)
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("encode results: %w", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write results: %w", err)
	}
	return nil
}

// Load reads a file written by Save.
func Load(path string) (Run, error) {
	var r Run
	data, err := os.ReadFile(path)
	if err != nil {
		return r, fmt.Errorf("read results: %w", err)
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return r, fmt.Errorf("decode %s: %w", path, err)
	}
	return r, nil
}
