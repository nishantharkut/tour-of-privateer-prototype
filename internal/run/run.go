// Package run executes tour checks in a shared, temporary workspace.
package run

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/nishantharkut/tour-of-privateer-prototype/internal/step"
)

type Workspace struct {
	Root string
	dir  string
	env  []string
}

func NewWorkspace(env []string) (*Workspace, error) {
	parent, err := filepath.Abs(os.TempDir())
	if err != nil {
		return nil, fmt.Errorf("resolve temporary directory: %w", err)
	}
	root, err := os.MkdirTemp(parent, "tourcheck-")
	if err != nil {
		return nil, fmt.Errorf("create workspace: %w", err)
	}
	w := &Workspace{Root: root, dir: filepath.Join(root, "work")}
	home, tmp := filepath.Join(root, "home"), filepath.Join(root, "tmp")
	for _, dir := range []string{w.dir, home, tmp} {
		if err := os.Mkdir(dir, 0700); err != nil {
			return nil, errors.Join(fmt.Errorf("create %s: %w", dir, err), w.Close())
		}
	}
	w.env = append(slices.Clone(env), "HOME="+home, "TMPDIR="+tmp, "PWD="+w.dir)
	return w, nil
}

func (w *Workspace) Close() error {
	// Go makes its module cache read-only, so directories must be writable before they can be emptied.
	_ = filepath.WalkDir(w.Root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() {
			return os.Chmod(path, 0700)
		}
		return nil
	})
	if err := os.RemoveAll(w.Root); err != nil {
		return fmt.Errorf("remove workspace: %w", err)
	}
	return nil
}

type Result struct {
	Output string
	Err    error
}

func (w *Workspace) Execute(parent context.Context, b step.Block) Result {
	ctx, cancel := context.WithTimeout(parent, b.Timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sh", "-e", "-c", b.Script)
	cmd.Dir, cmd.Env = w.dir, w.env
	// Kill the shell and its children together, including pipeline processes.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil {
			if errors.Is(err, syscall.ESRCH) {
				return os.ErrProcessDone
			}
			return err
		}
		return nil
	}
	cmd.WaitDelay = 250 * time.Millisecond

	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	err := cmd.Run()
	return Result{Output: output.String(), Err: checkExit(ctx, b, err)}
}

func checkExit(ctx context.Context, b step.Block, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("timed out after %s: %w", b.Timeout, ctx.Err())
	}
	if ctx.Err() != nil {
		return fmt.Errorf("run shell: %w", ctx.Err())
	}
	code := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() < 0 {
			return fmt.Errorf("run shell: %w", err)
		}
		code = exit.ExitCode()
	}
	if !slices.Contains(b.ExitCodes, code) {
		return fmt.Errorf("exit %d, want one of %v", code, b.ExitCodes)
	}
	return nil
}

func Match(output string, e step.Expectation) error {
	if e.Pattern != nil {
		if e.Pattern.MatchString(output) {
			return nil
		}
	} else if strings.Contains(output, e.Text) {
		return nil
	}
	return fmt.Errorf("output did not match %q", e.Text)
}
