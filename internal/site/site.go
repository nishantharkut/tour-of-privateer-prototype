package site

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/nishantharkut/tour-of-privateer-prototype/internal/step"
)

//go:embed assets
var assets embed.FS

const repository = "https://github.com/nishantharkut/tour-of-privateer-prototype"

type view struct {
	Page       page
	File       string // output file name
	Source     string // repository path of the Markdown page
	Topic      string
	Number     int // within the topic
	Index      int // within the tour
	Commands   []command
	State      string // passed, failed, or unchecked
	Prev, Next *view
}

type command struct {
	Script string // what the reader copies and tourcheck runs
	Line   int
	Result *Result
}

type topic struct {
	Name  string
	Pages []*view
}

type siteData struct {
	Topics     []*topic
	Current    *view
	First      *view
	Sample     *example // the last recorded example, shown on the first page
	Checked    string
	Version    string
	Total      int
	Passed     int
	Failed     int
	Unchecked  int
	Repository string
}

var (
	number  = regexp.MustCompile(`^[0-9]+-`)
	version = regexp.MustCompile(`(?m)^([0-9]+\.[0-9]+\.[0-9]+\S*)$`)
)

// Build writes the website and returns the number of tour pages.
func Build(dir string, steps []step.Step, run Run) (int, error) {
	results := make(map[string]*Result)
	for i := range run.Results {
		r := &run.Results[i]
		results[fmt.Sprintf("%s:%d", r.Path, r.Line)] = r
	}

	data := siteData{Repository: repository, Total: len(steps)}
	files := make(map[string]string)
	for _, s := range steps {
		files[filepath.ToSlash(s.Path)] = outputName(s.Path)
	}
	var previous *view
	for _, s := range steps {
		source := filepath.ToSlash(s.Path)
		p, err := parsePage(s.Source, func(target string) (string, error) { return resolve(source, target, files) })
		if err != nil {
			return 0, fmt.Errorf("%s: %w", source, err)
		}
		v := &view{Page: p, File: files[source], Source: source, Topic: topicName(source), State: "passed"}
		for _, b := range s.Blocks {
			c := command{Script: b.Script, Line: b.Line, Result: results[fmt.Sprintf("%s:%d", source, b.Line)]}
			switch {
			case c.Result == nil || c.Result.Skipped != "":
				if v.State == "passed" {
					v.State = "unchecked"
				}
			case !c.Result.Passed():
				v.State = "failed"
			}
			v.Commands = append(v.Commands, c)
		}
		switch v.State {
		case "passed":
			data.Passed++
		case "failed":
			data.Failed++
		default:
			data.Unchecked++
		}
		if len(data.Topics) == 0 || data.Topics[len(data.Topics)-1].Name != v.Topic {
			data.Topics = append(data.Topics, &topic{Name: v.Topic})
		}
		t := data.Topics[len(data.Topics)-1]
		t.Pages = append(t.Pages, v)
		v.Number = len(t.Pages)
		v.Index = data.Passed + data.Failed + data.Unchecked
		if previous != nil {
			previous.Next, v.Prev = v, previous
		}
		previous = v
	}
	if len(steps) > 0 {
		data.First = data.Topics[0].Pages[0]
		for v := data.First; v != nil; v = v.Next {
			for _, it := range items(v) {
				if it.Example != nil && it.Example.Recorded() && it.Example.Command.Result.Passed() {
					data.Sample = it.Example
				}
			}
		}
	}
	if !run.Started.IsZero() {
		data.Checked = run.Started.Format("2 January 2006")
		for _, r := range run.Results {
			if m := version.FindStringSubmatch(r.Output); strings.HasSuffix(r.Path, "01-install-privateer.md") && m != nil {
				data.Version = m[1]
				break
			}
		}
	}

	templates, err := template.New("").Funcs(template.FuncMap{
		"items": items,
		"lines": outputLines,
		"code":  codeLines,
		"expected": func(text string) template.HTML {
			label := "Output contains"
			if pattern, ok := strings.CutPrefix(text, "re:"); ok {
				label, text = "Output matches the pattern", strings.TrimSpace(pattern)
			}
			return template.HTML(label + " <code>" + template.HTMLEscapeString(text) + "</code>")
		},
		"source": func(v *view) string { return repository + "/blob/main/" + v.Source },
		"stale": func(v *view) string {
			return repository + "/issues/new?title=" + url.QueryEscape("Tour page is out of date: "+v.Page.Title)
		},
	}).ParseFS(assets, "assets/*.html")
	if err != nil {
		return 0, fmt.Errorf("parse templates: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, fmt.Errorf("create site: %w", err)
	}
	write := func(name, tmpl string, d siteData) error {
		file, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("create page: %w", err)
		}
		defer file.Close()
		if err := templates.ExecuteTemplate(file, tmpl, d); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
		return nil
	}
	if err := write("index.html", "index.html", data); err != nil {
		return 0, err
	}
	for _, t := range data.Topics {
		for _, v := range t.Pages {
			d := data
			d.Current = v
			if err := write(v.File, "step.html", d); err != nil {
				return 0, err
			}
		}
	}
	if err := copyAssets(dir); err != nil {
		return 0, err
	}
	return len(steps), nil
}

// copyAssets writes the stylesheet, script and fonts next to the pages.
func copyAssets(dir string) error {
	return fs.WalkDir(assets, "assets", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(name, "assets")))
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if path.Ext(name) == ".html" {
			return nil
		}
		content, err := assets.ReadFile(name)
		if err != nil {
			return err
		}
		return os.WriteFile(target, content, 0o644)
	})
}

// outputName turns tour/01-run-plugins/04-run-scan.md into run-plugins-run-scan.html.
func outputName(source string) string {
	dir, file := path.Split(filepath.ToSlash(source))
	name := number.ReplaceAllString(path.Base(dir), "") + "-" + number.ReplaceAllString(strings.TrimSuffix(file, ".md"), "")
	return name + ".html"
}

func topicName(source string) string {
	name := strings.ReplaceAll(number.ReplaceAllString(path.Base(path.Dir(source)), ""), "-", " ")
	return strings.ToUpper(name[:1]) + name[1:]
}

// resolve points links between pages at the generated files and other relative links at the repository.
func resolve(from, target string, files map[string]string) (string, error) {
	u, err := url.Parse(target)
	if err != nil {
		return "", fmt.Errorf("bad link %q: %w", target, err)
	}
	if u.IsAbs() {
		if u.Scheme != "https" {
			return "", fmt.Errorf("link %q is not https", target)
		}
		return target, nil
	}
	full := path.Join(path.Dir(from), u.Path)
	if file, ok := files[full]; ok {
		return file, nil
	}
	if strings.HasPrefix(full, "..") {
		return "", fmt.Errorf("link %q leaves the repository", target)
	}
	return repository + "/blob/main/" + full, nil
}
