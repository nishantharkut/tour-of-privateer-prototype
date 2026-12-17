package site

import (
	"html/template"
	"path"
	"regexp"
	"strings"
)

// item is one piece of a page in reading order: prose, a task, loose code, or an example.
type item struct {
	Prose   template.HTML
	Task    bool
	Code    string
	Example *example
}

// example is a command with its recorded output, beside the file it works on.
type example struct {
	Files   []file // shown as tabs when there is more than one
	Shown   string // the script without its tour:hide parts, empty if the reader only saves a file
	Command *command
	// Alt is the same command after one line of the file changed. The page lets the reader switch.
	Alt        *example
	Task, Done template.HTML
}

// Recorded reports whether there is real output to show.
func (e *example) Recorded() bool {
	return e.Shown != "" && e.Command != nil && e.Command.Result != nil && e.Command.Result.Skipped == ""
}

// Wide reports whether the file needs the full width: there is no terminal, or its lines are long.
func (e *example) Wide() bool {
	return e.Shown == "" || len(e.Files) > 0 && path.Ext(e.Files[0].Name) == ".go"
}

type file struct{ Name, Content string }

type codeLine struct {
	HTML    template.HTML
	Changed bool
	Old     string // the value in this example and in the other one
	New     string
}

type outputLine struct{ Class, Text string }

var (
	heredoc   = regexp.MustCompile(`(?s)cat > (\S+) <<'?(\w+)'?\n(.*?)\n(\w+)\n`)
	yamlKey   = regexp.MustCompile(`^(\s*(?:- )?)([\w-]+):(.*)$`)
	listItem  = regexp.MustCompile(`^(\s*- )(.*)$`)
	variable  = regexp.MustCompile(`\$\{(\w+):-([^}]*)\}`)
	timestamp = regexp.MustCompile(`^\d{4}-\d\d-\d\dT\S+\s+`)
	shutdown  = regexp.MustCompile(`plugin process exited|Plugin for \S+ completed|Unexpected exit from|use of closed network connection`)
)

// items groups the blocks of a page. A file and the command after it become one example, and two
// examples that differ in one line of the same file become one example the reader can switch.
func items(v *view) []item {
	var all []item
	var files []file
	for _, b := range v.Page.Blocks {
		switch {
		case b.File != "":
			files = append(files, file{b.File, b.Code})
		case b.Command:
			e := newExample(v, b, files)
			files = nil
			if n := len(all); n >= 2 && all[n-1].Task && all[n-2].Example != nil && oneLineApart(all[n-2].Example, e) {
				all[n-2].Example.Alt, all[n-2].Example.Task = e, all[n-1].Prose
				all = all[:n-1]
				continue
			}
			all = append(all, item{Example: e})
		case b.Code != "":
			all = append(all, item{Code: b.Code})
		default:
			if n := len(all); n > 0 && all[n-1].Example != nil && all[n-1].Example.Alt != nil && all[n-1].Example.Done == "" {
				all[n-1].Example.Done = b.HTML
				continue
			}
			all = append(all, item{Prose: b.HTML, Task: b.Task})
		}
	}
	return all
}

func newExample(v *view, b block, files []file) *example {
	e := &example{Files: files}
	for i := range v.Commands {
		if v.Commands[i].Line == b.Line {
			e.Command = &v.Commands[i]
		}
	}
	script := b.Code
	if m := heredoc.FindStringSubmatch(script); m != nil && m[2] == m[4] {
		e.Files = append(e.Files, file{m[1], m[3]})
		script = strings.Replace(script, m[0], "", 1)
	}
	// tourcheck runs the whole script. The page leaves out setup and checks a reader does by hand.
	hidden := false
	var shown []string
	for _, line := range strings.Split(script, "\n") {
		switch strings.TrimSpace(line) {
		case "# tour:hide":
			hidden = true
		case "# tour:show":
			hidden = false
		default:
			if !hidden {
				shown = append(shown, line)
			}
		}
	}
	e.Shown = strings.TrimSpace(strings.Join(shown, "\n"))
	return e
}

func oneLineApart(a, b *example) bool {
	if len(a.Files) != 1 || len(b.Files) != 1 || a.Files[0].Name != b.Files[0].Name || a.Command == nil || b.Command == nil {
		return false
	}
	x, y := strings.Split(a.Files[0].Content, "\n"), strings.Split(b.Files[0].Content, "\n")
	if len(x) != len(y) {
		return false
	}
	changed := 0
	for i := range x {
		if x[i] != y[i] {
			changed++
		}
	}
	return changed == 1
}

// codeLines colours YAML keys, turns ${NAME:-value} into a field the reader can fill in, and marks the
// line that differs from the other version of the file.
func codeLines(e *example, f file) []codeLine {
	var other []string
	if e.Alt != nil {
		other = strings.Split(e.Alt.Files[0].Content, "\n")
	}
	yaml := path.Ext(f.Name) == ".yml" || path.Ext(f.Name) == ".yaml"
	var all []codeLine
	for i, text := range strings.Split(f.Content, "\n") {
		prefix, value := "", text
		if m := yamlKey.FindStringSubmatch(text); yaml && m != nil {
			prefix, value = template.HTMLEscapeString(m[1])+`<span class="key">`+m[2]+`</span>:`, m[3]
		} else if m := listItem.FindStringSubmatch(text); yaml && m != nil {
			prefix, value = template.HTMLEscapeString(m[1]), m[2]
		}
		line := codeLine{HTML: template.HTML(prefix + fields(value))}
		if other != nil && other[i] != text {
			_, changed, _ := strings.Cut(other[i], ":")
			if m := listItem.FindStringSubmatch(other[i]); m != nil {
				changed = m[2]
			}
			space := value[:len(value)-len(strings.TrimLeft(value, " "))]
			line = codeLine{HTML: template.HTML(prefix + space), Changed: true, Old: strings.TrimSpace(value), New: strings.TrimSpace(changed)}
		}
		all = append(all, line)
	}
	return all
}

func fields(value string) string {
	value = template.HTMLEscapeString(value)
	return variable.ReplaceAllString(value, `<span class="field" data-name="$1">$2</span>`)
}

// outputLines drops timestamps and shutdown messages and marks the lines a reader looks for first.
func outputLines(output string) []outputLine {
	var all []outputLine
	for _, text := range strings.Split(output, "\n") {
		if shutdown.MatchString(text) {
			continue
		}
		text = timestamp.ReplaceAllString(text, "")
		class := ""
		switch {
		case strings.Contains(text, "[ERROR]"), strings.HasPrefix(text, "Error:"):
			class = "bad"
		case strings.HasPrefix(text, "Successfully"), strings.HasPrefix(text, "ok "):
			class = "good"
		}
		all = append(all, outputLine{class, text})
	}
	return all
}
