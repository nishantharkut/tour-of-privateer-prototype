// Package step reads tour checks from Markdown.
package step

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Step struct {
	Path   string
	Source string // the whole Markdown page
	Blocks []Block
}

type Block struct {
	Line         int
	Script       string
	ExitCodes    []int
	Timeout      time.Duration
	Requires     []string
	Expectations []Expectation
}

type Expectation struct {
	Line    int
	Text    string
	Pattern *regexp.Regexp
}

// Parse reads top-level fenced code blocks with tour annotations.
func Parse(path string, r io.Reader) (Step, error) {
	s := Step{Path: path}
	data, err := io.ReadAll(r)
	if err != nil {
		return s, fmt.Errorf("%s: read markdown: %w", path, err)
	}

	s.Source = strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(s.Source, "\n")
	for i := 0; i < len(lines); i++ {
		marker, info, indent := fence(lines[i])
		if marker == "" {
			continue
		}
		line := i + 1
		fields := strings.Fields(info)
		annotated := slices.ContainsFunc(fields, func(field string) bool {
			return strings.HasPrefix(field, "tour:")
		})

		start := i + 1
		for i = start; i < len(lines); i++ {
			end, rest, _ := fence(lines[i])
			if strings.HasPrefix(end, marker) && rest == "" {
				break
			}
		}
		if !annotated {
			continue
		}
		if i == len(lines) {
			return s, fmt.Errorf("%s:%d: unclosed tour fence", path, line)
		}
		body := lines[start:i]
		for j, text := range body {
			for range indent {
				text = strings.TrimPrefix(text, " ")
			}
			body[j] = text
		}
		if err := s.addBlock(fields, body, line); err != nil {
			return s, fmt.Errorf("%s:%d: %w", path, line, err)
		}
	}
	if len(s.Blocks) == 0 {
		return s, fmt.Errorf("%s: no tour:run blocks", path)
	}
	return s, nil
}

func fence(line string) (marker, info string, indent int) {
	trimmed := strings.TrimLeft(line, " ")
	indent = len(line) - len(trimmed)
	if indent > 3 || len(trimmed) == 0 || (trimmed[0] != '`' && trimmed[0] != '~') {
		return "", "", 0
	}
	n := 1
	for n < len(trimmed) && trimmed[n] == trimmed[0] {
		n++
	}
	if n < 3 {
		return "", "", 0
	}
	return trimmed[:n], strings.TrimSpace(trimmed[n:]), indent
}

func (s *Step) addBlock(fields, body []string, line int) error {
	if len(fields) >= 2 && fields[0] == "sh" && fields[1] == "tour:run" {
		b := Block{Line: line, Script: strings.Join(body, "\n"), ExitCodes: []int{0}, Timeout: 30 * time.Second}
		if strings.TrimSpace(b.Script) == "" {
			return fmt.Errorf("empty tour:run block")
		}
		if err := b.parseOptions(fields[2:]); err != nil {
			return err
		}
		s.Blocks = append(s.Blocks, b)
		return nil
	}
	if len(fields) != 2 || fields[0] != "text" || fields[1] != "tour:expect" {
		return fmt.Errorf("expected sh tour:run [options] or text tour:expect")
	}
	if len(s.Blocks) == 0 {
		return fmt.Errorf("tour:expect needs a preceding tour:run in the same step")
	}
	b := &s.Blocks[len(s.Blocks)-1]
	count := len(b.Expectations)
	for i, text := range body {
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		e := Expectation{Line: line + i + 1, Text: text}
		if pattern, ok := strings.CutPrefix(text, "re:"); ok {
			pattern = strings.TrimSpace(pattern)
			if pattern == "" {
				return fmt.Errorf("line %d: empty regular expression", e.Line)
			}
			var err error
			e.Pattern, err = regexp.Compile(pattern)
			if err != nil {
				return fmt.Errorf("line %d: invalid regular expression: %w", e.Line, err)
			}
		}
		b.Expectations = append(b.Expectations, e)
	}
	if len(b.Expectations) == count {
		return fmt.Errorf("empty tour:expect block")
	}
	return nil
}

func (b *Block) parseOptions(options []string) error {
	seen := make(map[string]bool)
	for _, option := range options {
		key, value, ok := strings.Cut(option, "=")
		if !ok || value == "" {
			return fmt.Errorf("expected key=value, got %q", option)
		}
		if seen[key] {
			return fmt.Errorf("duplicate option %q", key)
		}
		seen[key] = true
		switch key {
		case "exit":
			b.ExitCodes = nil
			for code := range strings.SplitSeq(value, ",") {
				n, err := strconv.ParseUint(code, 10, 8)
				if err != nil {
					return fmt.Errorf("invalid exit code %q (want 0 through 255)", code)
				}
				if slices.Contains(b.ExitCodes, int(n)) {
					return fmt.Errorf("duplicate exit code %d", n)
				}
				b.ExitCodes = append(b.ExitCodes, int(n))
			}
		case "timeout":
			d, err := time.ParseDuration(value)
			if err != nil || d <= 0 {
				return fmt.Errorf("invalid timeout %q (want a positive Go duration)", value)
			}
			b.Timeout = d
		case "requires":
			for tag := range strings.SplitSeq(value, ",") {
				if tag != "network" && tag != "long-build" {
					return fmt.Errorf("unknown requirement %q (want network or long-build)", tag)
				}
				if slices.Contains(b.Requires, tag) {
					return fmt.Errorf("duplicate requirement %q", tag)
				}
				b.Requires = append(b.Requires, tag)
			}
		default:
			return fmt.Errorf("unknown option %q", key)
		}
	}
	return nil
}
