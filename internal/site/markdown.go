package site

import (
	"fmt"
	"html/template"
	"regexp"
	"strings"
)

// block is one piece of a page: prose, a plain code example, or a tour:run command.
type block struct {
	HTML    template.HTML
	Code    string
	File    string // name of the file this code shows
	Task    bool   // a paragraph that starts with **Try it.**
	Command bool
	Line    int
}

type page struct {
	Title  string
	Blocks []block
}

var (
	inlineCode = regexp.MustCompile("`([^`]+)`")
	link       = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	bold       = regexp.MustCompile(`\*\*([^*]+)\*\*`)
)

// parsePage reads the small Markdown subset the tour uses: one title, paragraphs, and fenced code.
// Anything else is an error, so a page never renders wrongly without notice.
func parsePage(source string, href func(string) (string, error)) (page, error) {
	var p page
	var text []string
	flush := func() error {
		if len(text) == 0 {
			return nil
		}
		html, err := inline(strings.Join(text, " "), href)
		p.Blocks = append(p.Blocks, block{HTML: html, Task: strings.HasPrefix(text[0], "**Try it.**")})
		text = nil
		return err
	}
	lines := strings.Split(source, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "```"):
			if err := flush(); err != nil {
				return p, err
			}
			marker := line[:len(line)-len(strings.TrimLeft(line, "`"))]
			info, start := strings.Fields(line[len(marker):]), i+1
			for i++; i < len(lines) && strings.TrimSpace(lines[i]) != marker; i++ {
			}
			if i == len(lines) {
				return p, fmt.Errorf("line %d: unclosed code block", start)
			}
			if len(info) > 1 && info[1] == "tour:expect" {
				continue // shown with the recorded result
			}
			file := ""
			if len(info) > 1 {
				file, _ = strings.CutPrefix(info[1], "file=")
				if file == info[1] {
					file = ""
				}
			}
			p.Blocks = append(p.Blocks, block{
				File: file,
				Code: strings.Join(lines[start:i], "\n"), Line: start,
				Command: len(info) > 1 && info[1] == "tour:run",
			})
		case trimmed == "":
			if err := flush(); err != nil {
				return p, err
			}
		case strings.HasPrefix(line, "# ") && p.Title == "":
			p.Title = strings.TrimSpace(line[2:])
		case strings.HasPrefix(line, "#"), strings.HasPrefix(trimmed, "- "), strings.HasPrefix(trimmed, "* "), strings.HasPrefix(trimmed, "|"), strings.HasPrefix(trimmed, ">"):
			return p, fmt.Errorf("line %d: the site does not support this Markdown yet: %s", i+1, trimmed)
		default:
			text = append(text, trimmed)
		}
	}
	if p.Title == "" {
		return p, fmt.Errorf("page has no title")
	}
	return p, flush()
}

func inline(text string, href func(string) (string, error)) (template.HTML, error) {
	var b strings.Builder
	var failed error
	prose := func(s string) string {
		s = template.HTMLEscapeString(s)
		s = bold.ReplaceAllString(s, "<strong>$1</strong>")
		return link.ReplaceAllStringFunc(s, func(m string) string {
			part := link.FindStringSubmatch(m)
			target, err := href(part[2])
			if err != nil {
				failed = err
			}
			return `<a href="` + template.HTMLEscapeString(target) + `">` + part[1] + `</a>`
		})
	}
	last := 0
	for _, m := range inlineCode.FindAllStringSubmatchIndex(text, -1) {
		b.WriteString(prose(text[last:m[0]]))
		b.WriteString("<code>" + template.HTMLEscapeString(text[m[2]:m[3]]) + "</code>")
		last = m[1]
	}
	b.WriteString(prose(text[last:]))
	return template.HTML(b.String()), failed
}
