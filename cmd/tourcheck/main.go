package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/nishantharkut/tour-of-privateer-prototype/internal/run"
	"github.com/nishantharkut/tour-of-privateer-prototype/internal/site"
	"github.com/nishantharkut/tour-of-privateer-prototype/internal/step"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := command(ctx, os.Args[1:], os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func command(ctx context.Context, args []string, out io.Writer) error {
	const usage = "usage:\n  tourcheck list <dir>\n  tourcheck run [-v] [-keep] [-env NAME=VALUE] [-pass NAME] [-map-github-token] [-skip TAG] [-json FILE] <step.md or dir>...\n  tourcheck site [-results FILE] -out DIR <dir>"
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "list":
		if len(args) != 2 {
			return errors.New(usage)
		}
		info, err := os.Stat(args[1])
		if err != nil {
			return fmt.Errorf("list steps: %w", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("list needs a directory, got %q", args[1])
		}
		steps, err := loadSteps(args[1:])
		if err != nil {
			return err
		}
		list(out, steps)
		return nil
	case "run":
		flags := flag.NewFlagSet("run", flag.ContinueOnError)
		flags.SetOutput(out)
		verbose := flags.Bool("v", false, "show full command output")
		keep := flags.Bool("keep", false, "keep the temporary workspace")
		record := flags.String("json", "", "write every result to this file, for tourcheck site")
		mapToken := flags.Bool("map-github-token", false, "set PVTR_VARS_TOKEN from GITHUB_TOKEN")
		var passes, values, skip []string
		flags.Func("pass", "pass through an environment variable by name (repeatable)", func(name string) error {
			passes = append(passes, name)
			return nil
		})
		flags.Func("env", "set NAME=VALUE in the child environment (repeatable)", func(value string) error {
			values = append(values, value)
			return nil
		})
		flags.Func("skip", "skip commands requiring network or long-build (repeatable)", func(tag string) error {
			if tag != "network" && tag != "long-build" {
				return fmt.Errorf("unknown requirement %q", tag)
			}
			skip = append(skip, tag)
			return nil
		})
		if err := flags.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil
			}
			return err
		}
		if flags.NArg() == 0 {
			return errors.New(usage)
		}
		steps, err := loadSteps(flags.Args())
		if err != nil {
			return err
		}
		env, err := environment(passes, values, *mapToken)
		if err != nil {
			return err
		}
		return runSteps(ctx, out, steps, env, skip, *verbose, *keep, *record)
	case "site":
		return buildSite(args[1:], out)
	case "-h", "--help", "help":
		fmt.Fprintln(out, usage)
		return nil
	default:
		return errors.New(usage)
	}
}

func loadSteps(paths []string) ([]step.Step, error) {
	var steps []step.Step
	read := func(path string) error {
		file, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("open step: %w", err)
		}
		defer file.Close()
		s, err := step.Parse(path, file)
		if err != nil {
			return err
		}
		steps = append(steps, s)
		return nil
	}
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("find steps: %w", err)
		}
		if !info.IsDir() {
			if !info.Mode().IsRegular() || filepath.Ext(path) != ".md" {
				return nil, fmt.Errorf("%s: want a Markdown file or directory", path)
			}
			if err := read(path); err != nil {
				return nil, err
			}
			continue
		}
		count := len(steps)
		err = filepath.WalkDir(path, func(name string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.Type().IsRegular() && filepath.Ext(name) == ".md" && entry.Name() != "README.md" {
				return read(name)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("walk %s: %w", path, err)
		}
		if len(steps) == count {
			return nil, fmt.Errorf("%s: no Markdown steps found", path)
		}
	}
	return steps, nil
}

func environment(passes, values []string, mapToken bool) ([]string, error) {
	validName := regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	validate := func(name string) error {
		if !validName.MatchString(name) {
			return fmt.Errorf("invalid environment variable name %q", name)
		}
		switch name {
		case "PATH", "HOME", "TMPDIR", "PWD", "OLDPWD":
			return fmt.Errorf("%s is managed by tourcheck", name)
		}
		return nil
	}

	env := map[string]string{"PATH": os.Getenv("PATH")}
	for _, name := range passes {
		if err := validate(name); err != nil {
			return nil, err
		}
		value, ok := os.LookupEnv(name)
		if !ok {
			return nil, fmt.Errorf("-pass %s: variable is unset", name)
		}
		env[name] = value
	}
	for _, assignment := range values {
		name, value, ok := strings.Cut(assignment, "=")
		if !ok {
			return nil, errors.New("-env needs NAME=VALUE")
		}
		if err := validate(name); err != nil {
			return nil, err
		}
		env[name] = value
	}
	if mapToken {
		token, ok := env["GITHUB_TOKEN"]
		if !ok {
			token = os.Getenv("GITHUB_TOKEN")
		}
		if token == "" {
			return nil, errors.New("-map-github-token requires a nonempty GITHUB_TOKEN")
		}
		env["PVTR_VARS_TOKEN"] = token
	}
	result := make([]string, 0, len(env))
	for name, value := range env {
		result = append(result, name+"="+value)
	}
	return result, nil
}

func list(out io.Writer, steps []step.Step) {
	for _, s := range steps {
		fmt.Fprintln(out, s.Path)
		for _, b := range s.Blocks {
			fmt.Fprintf(out, "  line %d  run  exit %v  timeout %s", b.Line, b.ExitCodes, b.Timeout)
			if len(b.Requires) > 0 {
				fmt.Fprintf(out, "  requires %s", strings.Join(b.Requires, ","))
			}
			fmt.Fprintln(out)
			for _, e := range b.Expectations {
				fmt.Fprintf(out, "  line %d  expect %s\n", e.Line, e.Text)
			}
		}
	}
}

func runSteps(ctx context.Context, out io.Writer, steps []step.Step, env, skip []string, verbose, keep bool, record string) (err error) {
	w, err := run.NewWorkspace(env)
	if err != nil {
		return err
	}
	if keep {
		fmt.Fprintln(out, "workspace", w.Root)
	} else {
		defer func() { err = errors.Join(err, w.Close()) }()
	}

	log := site.Run{Started: time.Now().UTC()}
	if record != "" {
		defer func() { err = errors.Join(err, log.Save(record, w.Root, secrets(env))) }()
	}

	failures := 0
	report := func(path string, line int, check string, err error, output string, showOutput bool) {
		status := "ok"
		if err != nil {
			status = "FAIL"
			failures++
		}
		fmt.Fprintf(out, "%s %s:%d %s", status, path, line, check)
		if err != nil {
			fmt.Fprintf(out, " (%s)", err)
		}
		if showOutput && output != "" {
			fmt.Fprintf(out, " output %q", output)
		}
		fmt.Fprintln(out)
	}

	for _, s := range steps {
		for _, b := range s.Blocks {
			if err := ctx.Err(); err != nil {
				return err
			}
			if skips := slices.IndexFunc(b.Requires, func(tag string) bool {
				return slices.Contains(skip, tag)
			}); skips >= 0 {
				fmt.Fprintf(out, "skip %s:%d requires %s\n", s.Path, b.Line, b.Requires[skips])
				log.Results = append(log.Results, site.Result{Path: filepath.ToSlash(s.Path), Line: b.Line, Skipped: b.Requires[skips]})
				continue
			}
			began := time.Now()
			result := w.Execute(ctx, b)
			entry := site.Result{Path: filepath.ToSlash(s.Path), Line: b.Line, OK: result.Err == nil, Seconds: time.Since(began).Seconds(), Output: result.Output}
			if result.Err != nil {
				entry.Error = result.Err.Error()
			}
			lastLines := tail(result.Output)
			output := lastLines
			if verbose {
				output = result.Output
			}
			report(s.Path, b.Line, "exit "+fmt.Sprint(b.ExitCodes), result.Err, output, verbose || result.Err != nil)
			for _, e := range b.Expectations {
				err := run.Match(result.Output, e)
				report(s.Path, e.Line, fmt.Sprintf("expect %q", e.Text), err, lastLines, err != nil)
				entry.Checks = append(entry.Checks, site.Check{Text: e.Text, OK: err == nil})
			}
			log.Results = append(log.Results, entry)
		}
	}
	if failures > 0 {
		return fmt.Errorf("%d check(s) failed", failures)
	}
	return nil
}

// secrets returns the token values that must never reach a results file.
func secrets(env []string) []string {
	var found []string
	for _, assignment := range env {
		name, value, _ := strings.Cut(assignment, "=")
		if value != "" && (strings.Contains(name, "TOKEN") || strings.Contains(name, "SECRET") || strings.Contains(name, "KEY")) {
			found = append(found, value)
		}
	}
	return found
}

func buildSite(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("site", flag.ContinueOnError)
	flags.SetOutput(out)
	results := flags.String("results", "", "results file written by tourcheck run -json")
	dir := flags.String("out", "", "directory to write the website to")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *dir == "" || flags.NArg() != 1 {
		return errors.New("usage: tourcheck site [-results FILE] -out DIR <dir>")
	}
	steps, err := loadSteps(flags.Args())
	if err != nil {
		return err
	}
	var log site.Run
	if *results != "" {
		if log, err = site.Load(*results); err != nil {
			return err
		}
	}
	count, err := site.Build(*dir, steps, log)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%d pages written to %s\n", count, *dir)
	return nil
}

func tail(output string) string {
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	if len(lines) > 5 {
		lines = lines[len(lines)-5:]
	}
	return strings.Join(lines, "\n")
}
