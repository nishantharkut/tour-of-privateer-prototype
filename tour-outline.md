# Walkthrough notes for the Tour of Privateer

These notes come from two Linux walkthroughs on December 14, 2026 with Privateer 0.26.0 and GitHub scanner 0.34.0. The numbered files in [tour/](tour/README.md) contain the current draft.

## Run plugins

| Step | What the walkthrough covered |
| --- | --- |
| [Install Privateer](tour/01-run-plugins/01-install-privateer.md) | Ran the installer and `pvtr version`. `pvtr doctor` also printed setup checks for the config, plugins, and hub. |
| [Install the scanner](tour/01-run-plugins/02-install-scanner.md) | Ran `pvtr install openssf/github-repo` and `pvtr list`. Install took about 20 seconds before printing anything. |
| [Write the config](tour/01-run-plugins/03-write-config.md) | Wrote the target, catalog, and applicability by hand. Read `pvtr init --help`. |
| [Run the scan](tour/01-run-plugins/04-run-scan.md) | Passed the token in `PVTR_VARS_TOKEN`. Exit 1 meant the run finished with a failed assessment. A missing token stopped the run with exit 3. |
| [Read the results](tour/01-run-plugins/05-read-results.md) | Opened the YAML and looked up a control. |
| [Change the applicability](tour/01-run-plugins/06-change-applicability.md) | Draft exercise. The walkthrough stopped after reading the first set of results. |

On December 10 the scanner released to new users was 0.33.2. The first-run tutorial failed at step 4 with `missing required variables: [token]`. Upstream fixed the problem. The weekly check installs the current release and scans with a token from the environment. [pvtr#442](https://github.com/privateerproj/pvtr/issues/442)

## Build plugins

| Step | What the walkthrough covered |
| --- | --- |
| [Write a catalog](tour/02-build-plugins/01-write-catalog.md) | Tried incomplete metadata, then used the complete [two-requirement catalog](examples/tour-plugin/tour-sample.yaml). |
| [Generate the project](tour/02-build-plugins/02-generate-scaffold.md) | Generated a plugin from the catalog and examined the vendored YAML and typed plan. |
| [Write a check](tour/02-build-plugins/03-write-assessment.md) | Read `owner` and `repo` in a loader, bound two Go steps, and tested the owner step with a table of payloads. |
| [Build the plugin](tour/02-build-plugins/04-build-plugin.md) | Built the binary and ran its tests. |
| [Run the plugin](tour/02-build-plugins/05-run-plugin.md) | Saw `2 Passed` in debug mode, then installed it under Privateer. A missing local plugin produced exit 4. |
| [Make your check fail](tour/02-build-plugins/06-make-it-fail.md) | An empty owner produced exit 1. |

The generator exited 0 even when metadata was incomplete. Without `metadata.id` the vendored file was called `catalog__.yaml` and the suite name was empty. Without a catalog `type` it started with `invalid ArtifactType: "Invalid"`. With that fixed but no `author.type` it started with `invalid EntityType: "Invalid"`. Both startup errors gave exit 3. The catalog step lists the fields that worked.

The generated `go.mod` required Go 1.27.4 in this walk. Go 1.26.12 with automatic toolchain selection downloaded the required version. With `GOTOOLCHAIN=local`, the build stopped and named both the required and running versions. The scaffold already included a `go.sum`.

The first generate, tidy, build, and vet took about 2 minutes 30 seconds. The module cache held 433 modules and used about 516 MB, plus about 411 MB of build cache. A warm rebuild took about 0.2 seconds. The walkthrough also reproduced the generated config target mismatch and the local plugin naming problem tracked by the site.

## Design choices to try

Keep each step focused on one thing a learner can observe. The running topic works by copying commands into a terminal. The build topic uses a typed Go assessment and a table-driven test to show how observations become results. A hosted environment with a warm Go module cache may help the build topic. That setup has yet to be tried.

`tourcheck` runs the same annotated commands shown to learners. The weekly workflow covers release changes in the running topic. It also runs the build steps, which catches scaffold and SDK changes. See the [Privateer first-run tutorial](https://privateerproj.com/tutorials/first-run/) and the [plugin how-to](https://privateerproj.com/how-to/build-a-plugin/).
