# Tour of Privateer prototype

[Open the Tour of Privateer](https://nishantharkut.github.io/tour-of-privateer-prototype/)

An unofficial OpenSSF LFX prototype with twelve lessons in two tracks. A Go tool called `tourcheck` runs the examples in the lesson Markdown and checks their exit codes and output. The deployed site replays the recorded output.

- [Run plugins](tour/01-run-plugins/01-install-privateer.md): install the CLI and scanner, configure a repository scan, read the results and change the maturity level.
- [Build plugins](tour/02-build-plugins/01-write-catalog.md): write a catalog, scaffold and build a Go plugin, run it and make a check fail. The [sample plugin](examples/tour-plugin/README.md) contains the complete example.

## What happens when a learner clears the owner

```mermaid
flowchart TD
    subgraph run["1. Execute the lesson"]
        direction LR
        lesson["Lesson Markdown<br/>Clear the owner"] --> checker["tourcheck"] --> pvtr["pvtr runs the plugin"]
    end

    subgraph compare["2. Check the recorded result"]
        direction LR
        exitcode["Exit code: 1"] ~~~ output["Output: owner is empty<br/>1 Passed, 0 Warnings, 1 Failed"]
    end

    subgraph result["3. Save the lesson verdict"]
        direction LR
        pass["Exit code and output match<br/>Lesson passes"] ~~~ fail["Either differs<br/>Lesson fails"]
    end

    run --> compare
    compare --> result
```

In [Make your check fail](tour/02-build-plugins/06-make-it-fail.md), a filled-in owner passes both requirements. An empty owner must fail `TOUR-01.01` and leave the other requirement passing. The checker requires the error message and the summary `1 Passed, 0 Warnings, 1 Failed`. The site builds from the original Markdown plus the [saved recording](results/local-run.json), so the reader can replay both outcomes. That recording covers 14 passing command blocks and 24 passing output assertions across the twelve lessons.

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

With a GitHub token available as `GITHUB_TOKEN`, run the first topic against the current Privateer release. Set the owner and repository to a target the token can read. The `-map-github-token` option passes it to the scanner as `PVTR_VARS_TOKEN`.

```sh
./tourcheck run -map-github-token \
    -env TOUR_OWNER=your-owner -env TOUR_REPOSITORY=your-repo \
    tour/01-run-plugins
```

Runs start in a fresh `HOME` and working directory. Each block gets its own shell and timeout. The checker reports unexpected exit codes or missing output. Use `-v` for full output, `-keep` to inspect the workspace, and `-env` or `-pass` to provide extra variables. Run only lesson commands you trust to execute as your user.

For the build topic, put `pvtr` on `PATH` and run:

```sh
./tourcheck run -env TOUR_ROOT="$PWD" tour/02-build-plugins
```

The [tour guide](tour/README.md) explains Markdown annotations and lesson order.

## Build the site from a recording

Run `make site` to build `site/index.html` from [the saved run](results/local-run.json). To record a new run, add `-json results.json` to `tourcheck run`, then run:

```sh
./tourcheck site -results results.json -out site tour
```

The [weekly workflow](.github/workflows/tour.yml) checks both tracks and refreshes the GitHub Pages site. The browser replays output. Hosted exercises and plugin publishing are future work.

## Notes from testing

- An older scanner missed the token set by the first-run tutorial. Scanner 0.34.0 fixed it. [pvtr #442](https://github.com/privateerproj/pvtr/issues/442)
- Generating from an incomplete catalog can succeed even though the plugin fails at startup. The build track starts with a complete catalog.
- The first build fetched 433 modules and used about 516 MB in the module cache. The generated plugin needed Go 1.27.4 in that run. The checker itself uses Go 1.26 and the standard library.

The [walkthrough notes](tour-outline.md) have the detailed observations.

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
