package step

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		check func(*testing.T, Step)
	}{
		{
			"defaults and literals",
			[]string{"# title", "```sh tour:run", "echo hello", "```", "```text tour:expect", " hello ", "```"},
			func(t *testing.T, s Step) {
				b := s.Blocks[0]
				if len(s.Blocks) != 1 || b.Line != 2 || b.Script != "echo hello" || !slices.Equal(b.ExitCodes, []int{0}) || b.Timeout != 30*time.Second {
					t.Fatalf("unexpected block %+v", b)
				}
				if len(b.Expectations) != 1 || b.Expectations[0] != (Expectation{Line: 6, Text: "hello"}) {
					t.Fatalf("unexpected expectations %+v", b.Expectations)
				}
			},
		},
		{
			"multiple blocks and regular expressions",
			[]string{"````md", "```sh tour:run", "ignored", "```", "````",
				"  ~~~sh tour:run timeout=120s exit=0,1 requires=network,long-build",
				"  echo 123", "  ~~~", "```text tour:expect", `re: ^[0-9]+$`, "```",
				"```text tour:expect", "123", "```", "```sh tour:run", "echo last", "```"},
			func(t *testing.T, s Step) {
				if len(s.Blocks) != 2 {
					t.Fatalf("want two run blocks, got %d", len(s.Blocks))
				}
				b := s.Blocks[0]
				if b.Script != "echo 123" || b.Timeout != 120*time.Second || !slices.Equal(b.ExitCodes, []int{0, 1}) ||
					!slices.Equal(b.Requires, []string{"network", "long-build"}) {
					t.Fatalf("unexpected first block %+v", b)
				}
				if len(b.Expectations) != 2 || b.Expectations[0].Pattern == nil ||
					!b.Expectations[0].Pattern.MatchString("123") || b.Expectations[1].Text != "123" ||
					len(s.Blocks[1].Expectations) != 0 {
					t.Fatalf("unexpected expectations %+v", s.Blocks)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse("test.md", strings.NewReader(strings.Join(tt.lines, "\r\n")))
			if err != nil {
				t.Fatal(err)
			}
			tt.check(t, got)
		})
	}
}

func TestMalformed(t *testing.T) {
	const run = "```sh tour:run\necho hello\n```\n"
	tests := []struct{ name, src, want string }{
		{"unknown marker", "```sh tour:rnu\necho hi\n```", "expected sh tour:run"},
		{"missing language", "```tour:run\necho hi\n```", "expected sh tour:run"},
		{"wrong language", "```bash tour:run\necho hi\n```", "expected sh tour:run"},
		{"unfinished", "```sh tour:run\necho hi", "unclosed tour fence"},
		{"no runs", "# Just a heading", "no tour:run blocks"},
		{"empty run", "```sh tour:run\n```", "empty tour:run"},
		{"early expectation", "```text tour:expect\nhello\n```", "needs a preceding"},
		{"expect options", run + "```text tour:expect timeout=1s\nhello\n```", "expected sh tour:run"},
		{"empty expect", run + "```text tour:expect\n\n```", "empty tour:expect"},
		{"bad expression", run + "```text tour:expect\nre: (\n```", "line 5: invalid regular expression"},
		{"empty expression", run + "```text tour:expect\nre: \n```", "line 5: empty regular expression"},
		{"dangling option", "```sh tour:run exit\necho hi\n```", "expected key=value"},
		{"duplicate option", "```sh tour:run exit=0 exit=1\necho hi\n```", "duplicate option"},
		{"unknown option", "```sh tour:run exits=0\necho hi\n```", "unknown option"},
		{"bad exit", "```sh tour:run exit=0,256\necho hi\n```", "invalid exit code"},
		{"bad timeout", "```sh tour:run timeout=0s\necho hi\n```", "invalid timeout"},
		{"bad requirement", "```sh tour:run requires=net\necho hi\n```", "unknown requirement"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse("bad.md", strings.NewReader(tt.src))
			if err == nil || !strings.Contains(err.Error(), "bad.md:") || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want bad.md with %q", err, tt.want)
			}
		})
	}
}

func ExampleParse() {
	s, err := Parse("hello.md", strings.NewReader("```sh tour:run\necho hello\n```\n```text tour:expect\nhello\n```"))
	if err != nil {
		panic(err)
	}
	fmt.Println(s.Blocks[0].Script)
	fmt.Println(s.Blocks[0].Expectations[0].Text)
	// Output:
	// echo hello
	// hello
}
