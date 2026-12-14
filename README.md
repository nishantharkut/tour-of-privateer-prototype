# tour-of-privateer-prototype

One step of a possible Tour of Privateer, and the script that keeps it honest.

- `step-01.md` is the step: install pvtr, add the GitHub scanner, run a scan.
- `tour-check.sh` runs the same commands in a clean temporary home directory and checks the output against what the step says. Usage:

      GITHUB_TOKEN=... ./tour-check.sh <owner> <repo>

  It is meant to run in CI on a schedule, so the tour fails the day a release, the hub or the SDK changes something a new user would see. In GitHub Actions, `GITHUB_TOKEN: ${{ github.token }}` is enough for a public repository.

Observed on 14 December 2026 (Linux, pvtr 0.26.0, plugin 0.34.0): all 10 checks pass.

## License

MIT, see LICENSE.
