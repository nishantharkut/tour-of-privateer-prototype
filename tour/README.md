# Tour of Privateer

1. [Run plugins](01-run-plugins/01-install-privateer.md). Start here to install Privateer, scan a repository, and read the results.
2. [Build plugins](02-build-plugins/01-write-catalog.md). With Privateer, Git, and Go available, turn a small catalog into a plugin. Follow the links through each topic in order.

Use a Linux or macOS shell, or WSL on Windows. If you copy commands into a terminal, start each topic in an empty directory. In the build topic, set `TOUR_ROOT` to the absolute path of this checkout before copying the example files.

## Step format

Each numbered Markdown file introduces one idea and ends with a next step. Use top-level fenced code blocks with an info string like the ones below.

````markdown
```sh tour:run exit=0,1 timeout=120s
echo "First check"
```

```text tour:expect
First check
re: (?m)^First check$
```
````

- `sh tour:run` runs its contents with `sh -e`. The default allowed exit code is `0`. Use `exit=` with comma-separated codes to allow other outcomes. The default timeout is `30s`. Use a Go duration such as `120s` or `15m` to change it.
- `# tour:hide` and `# tour:show` inside a run block mark setup and checks that a reader does by hand. `tourcheck` runs them, and the website leaves them out.
- A block such as `yaml file=config.yml` shows a file next to the run block after it. Several files become tabs. `${NAME:-value}` in a file becomes a field the reader can fill in.
- `text tour:expect` checks the combined standard output and standard error of the preceding run block in the same file. A line beginning with `re:` is a Go regular expression. Use `(?m)` to match the start or end of a line with `^` or `$`. Other nonblank lines match literal substrings. The checker trims surrounding whitespace from each expectation.
- `requires=network`, `requires=long-build`, or `requires=network,long-build` marks a block that needs those resources or depends on a preceding block that does. Pass `-skip network` or `-skip long-build` to skip marked blocks and their expectations.
- Unannotated fences are ordinary examples. A directory argument visits Markdown files recursively in filename order and skips `README.md`. Multiple arguments run in the order given.

Files and installed tools carry over between blocks. Shell variables, exports, and working directory changes are local to a block. See the [repository README](../README.md) for checker commands.
