package run

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/nishantharkut/tour-of-privateer-prototype/internal/step"
)

func TestMatch(t *testing.T) {
	tests := []struct {
		name, output string
		expect       step.Expectation
		want         bool
	}{
		{"literal substring", "hello world\n", step.Expectation{Text: "world"}, true},
		{"literal punctuation", "v1x2\n", step.Expectation{Text: "v1.2"}, false},
		{"regex line", "start\nv1.2\nend\n", step.Expectation{Pattern: regexp.MustCompile(`(?m)^v[0-9]+\.[0-9]+$`)}, true},
		{"regex missing", "v1x2\n", step.Expectation{Pattern: regexp.MustCompile(`v[0-9]+\.[0-9]+`)}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Match(tt.output, tt.expect); (err == nil) != tt.want {
				t.Fatalf("Match returned %v, want success %t", err, tt.want)
			}
		})
	}
}

func TestExitCodes(t *testing.T) {
	w := newTestWorkspace(t)
	tests := []struct {
		name, script string
		codes        []int
		want         string
	}{
		{"default success", "printf hello", []int{0}, ""},
		{"allowed failure", "sh -c 'exit 3'", []int{0, 3}, ""},
		{"unexpected failure", "sh -c 'exit 3'", []int{0, 1}, "exit 3, want one of [0 1]"},
		{"unexpected success", "echo hello", []int{1}, "exit 0, want one of [1]"},
		{"signal is not an exit code", "kill -TERM $$", []int{0, 143}, "signal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := w.Execute(t.Context(), step.Block{Script: tt.script, ExitCodes: tt.codes, Timeout: time.Second})
			if tt.want == "" && result.Err != nil ||
				tt.want != "" && (result.Err == nil || !strings.Contains(result.Err.Error(), tt.want)) {
				t.Fatalf("got %v, want error containing %q", result.Err, tt.want)
			}
		})
	}
}

func TestTimeout(t *testing.T) {
	w := newTestWorkspace(t)
	tests := []struct{ name, command string }{
		{"child", "sh -c 'sleep 10'"},
		{"inherited output pipe", "sleep 10 & wait"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			b := step.Block{Script: "echo started\n" + tt.command, ExitCodes: []int{0, 1}, Timeout: 200 * time.Millisecond}
			got := w.Execute(t.Context(), b)
			if got.Err == nil || !strings.Contains(got.Err.Error(), "timed out after 200ms") || got.Output != "started\n" {
				t.Fatalf("unexpected result %+v", got)
			}
			if elapsed := time.Since(start); elapsed > 3*time.Second {
				t.Fatalf("timeout took %s", elapsed)
			}
		})
	}
}

func TestWorkspaceIsolation(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TOURCHECK_PARENT_ONLY", "hidden")
	w := newTestWorkspace(t)
	other := newTestWorkspace(t)
	physicalDir, err := filepath.EvalSymlinks(w.dir)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, script, want string
		workspace          *Workspace
	}{
		{"local HOME and workdir",
			`printf '%s\n' "$HOME" "$(pwd -P)" "${TOURCHECK_PARENT_ONLY-unset}" "$TOURCHECK_ALLOWED"
echo marker > "$HOME/marker"
echo artifact > artifact`,
			filepath.Join(w.Root, "home") + "\n" + physicalDir + "\nunset\nvisible\n", w},
		{"files persist across blocks", `cat "$HOME/marker" artifact`, "marker\nartifact\n", w},
		{"fresh workspace starts empty", `test ! -e "$HOME/marker" && test ! -e artifact && echo clean`, "clean\n", other},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.workspace.Execute(t.Context(), step.Block{Script: tt.script, ExitCodes: []int{0}, Timeout: time.Second})
			if got.Err != nil || got.Output != tt.want {
				t.Fatalf("got %+v, want output %q", got, tt.want)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("HOME"), "marker")); !os.IsNotExist(err) {
		t.Fatalf("parent HOME was modified: %v", err)
	}
}

func newTestWorkspace(t *testing.T) *Workspace {
	t.Helper()
	w, err := NewWorkspace([]string{"PATH=" + os.Getenv("PATH"), "TOURCHECK_ALLOWED=visible"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := w.Close(); err != nil {
			t.Error(err)
		}
	})
	return w
}

func TestCloseRemovesReadOnlyDirectories(t *testing.T) {
	w, err := NewWorkspace(nil)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(w.Root, "home", "go", "pkg")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "file"), nil, 0400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0500); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(w.Root); !os.IsNotExist(err) {
		t.Fatalf("workspace still exists: %v", err)
	}
}
