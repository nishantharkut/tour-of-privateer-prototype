package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nishantharkut/tour-of-privateer-prototype/internal/step"
)

const first = "# First page\n\nUse `a < b` and [go on](02-second.md) or [the notes](../../notes.md).\n\n```sh tour:run\necho hi\n```\n\n```text tour:expect\nhi\n```\n"
const second = "# Second page\n\n```sh tour:run requires=network\necho <b>\n```\n\n```text tour:expect\n<b>\n```\n"

func pages(t *testing.T, run Run) map[string]string {
	t.Helper()
	var steps []step.Step
	for name, source := range map[string]string{"tour/01-run-plugins/01-first.md": first} {
		s, err := step.Parse(name, strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		steps = append(steps, s)
	}
	s, err := step.Parse("tour/01-run-plugins/02-second.md", strings.NewReader(second))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if n, err := Build(dir, append(steps, s), run); err != nil || n != 2 {
		t.Fatalf("Build = %d, %v", n, err)
	}
	got := make(map[string]string)
	for _, name := range []string{"index.html", "run-plugins-first.html", "run-plugins-second.html"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		got[name] = string(data)
	}
	return got
}

func TestBuildLinksAndEscapes(t *testing.T) {
	got := pages(t, Run{})
	for _, want := range []string{`href="run-plugins-second.html">go on`, repository + "/blob/main/notes.md", "a &lt; b", "Not run in the last check"} {
		if !strings.Contains(got["run-plugins-first.html"], want) {
			t.Errorf("first page is missing %q", want)
		}
	}
	if strings.Contains(got["run-plugins-second.html"], "echo <b>") {
		t.Error("script was not escaped")
	}
	if strings.Contains(got["index.html"], "1 of 2 pages passed") {
		t.Error("a page without a recorded run must not be shown as passed")
	}
}

func TestBuildShowsFailures(t *testing.T) {
	run := Run{Started: time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC), Results: []Result{
		{Path: "tour/01-run-plugins/01-first.md", Line: 5, OK: true, Output: "hi", Checks: []Check{{Text: "hi", OK: true}}},
		{Path: "tour/01-run-plugins/02-second.md", Line: 3, OK: true, Output: "changed", Checks: []Check{{Text: "<b>", OK: false}}},
	}}
	got := pages(t, run)
	if !strings.Contains(got["index.html"], "1 of 2 pages passed, 1 failed") {
		t.Error("index does not count the failure")
	}
	if !strings.Contains(got["run-plugins-second.html"], "failed its last check") {
		t.Error("failed page has no notice")
	}
	if strings.Contains(got["run-plugins-first.html"], "failed its last check") {
		t.Error("passing page shows a failure notice")
	}
}

func TestUnsupportedMarkdownIsAnError(t *testing.T) {
	for _, source := range []string{"# T\n\n- item\n", "# T\n\n## Sub\n", "no title\n", "# T\n\n```sh\nopen\n"} {
		if _, err := parsePage(source, func(s string) (string, error) { return s, nil }); err == nil {
			t.Errorf("parsePage(%q) succeeded", source)
		}
	}
}

func TestResolveRejectsUnsafeLinks(t *testing.T) {
	for _, target := range []string{"javascript:alert(1)", "http://example.com", "../../../../etc/passwd"} {
		if got, err := resolve("tour/a/b.md", target, nil); err == nil {
			t.Errorf("resolve(%q) = %q, want an error", target, got)
		}
	}
}

func TestSaveHidesSecretsAndPaths(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run.json")
	run := Run{Results: []Result{{Output: "\x1b[31mtoken s3cret\x1b[0m in /tmp/tourcheck-1/home/x\n10%\r100%\n", Error: "s3cret"}}}
	if err := run.Save(path, "/tmp/tourcheck-1", []string{"s3cret"}); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "token [hidden] in /home/you/x\n100%"; got.Results[0].Output != want || got.Results[0].Error != "[hidden]" {
		t.Errorf("got %q and %q, want %q", got.Results[0].Output, got.Results[0].Error, want)
	}
}

func TestItemsPairFilesAndSwitchExamples(t *testing.T) {
	v := &view{Index: 2, Commands: []command{{Line: 1, Script: "one"}, {Line: 2, Script: "two"}}}
	v.Page.Blocks = []block{
		{HTML: "intro"},
		{File: "a.yml", Code: "x: 1\nowner: me"}, {Command: true, Line: 1, Code: "# tour:hide\nsetup\n# tour:show\nrun a"},
		{HTML: "task", Task: true},
		{File: "a.yml", Code: "x: 1\nowner: \"\""}, {Command: true, Line: 2, Code: "run b"},
		{HTML: "done"}, {HTML: "outro"},
	}
	got := items(v)
	if len(got) != 3 || got[0].Prose != "intro" || got[2].Prose != "outro" {
		t.Fatalf("items = %+v", got)
	}
	e := got[1].Example
	if e.Shown != "run a" || e.Alt == nil || e.Alt.Command.Script != "two" || e.Task != "task" || e.Done != "done" {
		t.Errorf("example = %+v", e)
	}
	if lines := codeLines(e, e.Files[0]); lines[0].Changed || !lines[1].Changed || lines[1].Old != "me" || lines[1].New != `""` {
		t.Errorf("lines = %+v", lines)
	}
}

func TestHeredocBecomesTheFile(t *testing.T) {
	v := &view{Commands: []command{{Line: 1}}}
	e := newExample(v, block{Line: 1, Code: "cat > c.yml <<YAML\na: <b>\nb: \"${WHO:-me}\"\nYAML\n# tour:hide\ngrep a c.yml"}, nil)
	if len(e.Files) != 1 || e.Files[0].Name != "c.yml" || e.Shown != "" || e.Recorded() || !e.Wide() {
		t.Fatalf("example = %+v", e)
	}
	lines := codeLines(e, e.Files[0])
	if html := string(lines[0].HTML); strings.Contains(html, "<b>") {
		t.Errorf("file was not escaped: %s", html)
	}
	if html := string(lines[1].HTML); !strings.Contains(html, `data-name="WHO">me</span>`) {
		t.Errorf("no field for the variable: %s", html)
	}
}

// The files shown in the lesson must be the ones tourcheck builds and runs.
func TestLessonShowsTheExampleFiles(t *testing.T) {
	root := filepath.Join("..", "..")
	lesson, err := os.ReadFile(filepath.Join(root, "tour", "02-build-plugins", "03-write-assessment.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"data/data_collection.go", "evaluation_plans/evaluation_plans.go", "evaluation_plans/reusable_steps/tour.go"} {
		want, err := os.ReadFile(filepath.Join(root, "examples", "tour-plugin", name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(lesson), string(want)) {
			t.Errorf("the lesson does not show the current %s", name)
		}
	}
}

func TestOutputLinesKeepWhatMatters(t *testing.T) {
	got := outputLines("2026-12-17T16:30:28.805+0530 [ERROR] owner is empty\n2026-12-17T16:30:28.807+0530 [INFO]  plugin process exited: id=1")
	if len(got) != 1 || got[0] != (outputLine{"bad", "[ERROR] owner is empty"}) {
		t.Errorf("lines = %+v", got)
	}
}
