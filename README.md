# Tour of Privateer prototype

This is an unofficial prototype for the OpenSSF LFX Tour of Privateer mentorship. It gives new users a guided way to run a Privateer plugin and then build a small one in Go, as twelve short lessons you click through in order.

Every command in the tour is run against the current release. The website is built from that run, so each page shows the real output and whether it still matches. If a release breaks a page, the page says so.

- [Run plugins](tour/01-run-plugins/01-install-privateer.md) has six steps. Install `pvtr` and the GitHub scanner, configure and scan a repository, read one result, then change the maturity level.
- [Build plugins](tour/02-build-plugins/01-write-catalog.md) has six steps. Write a catalog, generate the project, write a check in Go, build it, run it, then make it fail.
- The [tour guide](tour/README.md) describes the file format and chapter order. The [walkthrough notes](tour-outline.md) record what was tried and what happened.

## Check the tour

Use Go 1.26 or later on Linux, macOS, or WSL. The checker reads commands and expected output from fenced blocks in the Markdown.

````markdown
```sh tour:run exit=0 timeout=5s
echo "hello Privateer"
```

```text tour:expect
hello Privateer
re: (?m)^hello .+$
```
````

```sh
make lint test
go run ./cmd/tourcheck list tour
go build ./cmd/tourcheck
```

With a GitHub token available as `GITHUB_TOKEN`, run the first topic against the current Privateer release. Set the owner and repository to a target the token can read.

```sh
./tourcheck run -map-github-token \
    -env TOUR_OWNER=your-owner -env TOUR_REPOSITORY=your-repo \
    tour/01-run-plugins
```

The checker starts the run with a fresh HOME and working directory. It gives each command block its own shell and timeout, captures both output streams, and reports the exit check and every expected line. A failed check includes a reason and the last few lines of output. The checker exits nonzero if any check fails.

The child environment starts with PATH and the workspace paths. Use `-env NAME=VALUE` to set a variable and `-pass NAME` to copy an exported value. Repeat either option for more variables. `-map-github-token` sets `PVTR_VARS_TOKEN` from `GITHUB_TOKEN`. Use `-v` for full output and `-keep` to inspect the workspace. Run only steps you trust to execute as your user.

To check the build topic, make `pvtr` available on PATH and run `./tourcheck run -env TOUR_ROOT="$PWD" tour/02-build-plugins`. Use `-skip network` for the offline catalog check.

## Build the website

```sh
make site
```

This writes `site/index.html` from the Markdown pages and `results/local-run.json`, the recorded run of 17 December 2026 with Privateer 0.26.0. It needs no Node, no network and no JavaScript to read. It scanned this repository. To record your own run, add `-json results.json` to `tourcheck run`, then pass the file to `tourcheck site -results results.json -out site tour`. Values of variables whose names contain TOKEN, SECRET or KEY are removed from the recorded output.

A code block such as ` ```yaml file=config.yml ` is shown beside the command after it. Two examples that differ in one line of the same file become one example the reader can switch, which is how the last lesson works. Its Run button replays the two recorded runs and executes nothing.

The [weekly workflow](.github/workflows/tour.yml) runs all twelve lessons with a token and publishes the site when GitHub Pages is enabled.

## What this covers

The prototype includes both topics, a standalone [sample plugin](examples/tour-plugin/README.md), and a weekly workflow that checks both topics against the current release and publishes the result. Its regular CI checks the Go code without Privateer, credentials, or network access during the tests. Hosted exercises and plugin publication are future work.

The first real run of the build topic, on December 17, found two mistakes here. The page promised a summary from `pvtr run`, which prints only errors unless you add `-l info`. And `tourcheck` could not delete its workspace after a Go build, because Go makes its module cache read-only. Both are fixed.

The first-run tutorial broke at step 4 on December 10, 2026. Scanner 0.33.2 could miss the token in `PVTR_VARS_TOKEN` and exit before scanning. Upstream fixed the issue. The December 14 walk used scanner 0.34.0 and Privateer 0.26.0. [pvtr#442](https://github.com/privateerproj/pvtr/issues/442)

The generator accepted catalogs with missing metadata and exited `0`. Plugins built from those catalogs could exit `3` at startup with `invalid ArtifactType` or `invalid EntityType`. The build topic includes a complete catalog and explains each required field.

The first plugin build resolved 433 modules and used about 516 MB in the module cache. The generated project also required Go 1.27.4 during the walk. The checker itself uses the Go standard library and runs on Go 1.26.

## Repository layout

| Path | Contents |
| --- | --- |
| `tour/` | Markdown steps and annotations for both topics |
| `cmd/tourcheck/` | Checker CLI |
| `internal/step/` | Step parser and tests |
| `internal/run/` | Command runner and tests |
| `internal/site/` | Website generator, templates and tests |
| `results/` | The recorded run that `make site` uses |
| `examples/tour-plugin/` | Standalone Go module with the catalog, loader, steps, and config |
| `.github/workflows/` | Go checks, and the weekly run that publishes the site |

See [how to contribute](CONTRIBUTING.md) and the [security policy](SECURITY.md).

[MIT License](LICENSE). The site follows the colours and typefaces of privateerproj.com and uses the Privateer logo and mascot from [its repository](https://github.com/privateerproj/site). They belong to the Privateer project, and this prototype is not an official Privateer site. The fonts (Inter, Space Grotesk, JetBrains Mono) are under the SIL Open Font License, with the texts in `internal/site/assets/fonts/`.
