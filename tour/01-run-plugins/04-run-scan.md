# Run the scan

The scanner needs a GitHub token that can read the repository. Put it in `PVTR_VARS_TOKEN`. If you already have one in `GITHUB_TOKEN`, run `export PVTR_VARS_TOKEN="$GITHUB_TOKEN"`.

```sh tour:run exit=0,1 timeout=120s requires=network
# tour:hide
export PATH="$HOME/.privateer/bin:$PATH"
# tour:show
pvtr run -c config.yml
```

```text tour:expect
re: my-repo_osps-baseline: [0-9]+ Passed, [0-9]+ Warnings, [0-9]+ Failed, ([0-9]+ Not Applicable, )?[0-9]+ Possible
```

An `[ERROR]` line looks like a crash, but it is a finding: the repository does not meet that requirement. The scan itself worked. Privateer exits with `1` when anything failed and `0` when nothing did, so `pvtr run -c config.yml && ls results` never gets to `ls` on most repositories.

Exit code `3` is different. It means the plugin never started, and a missing token is the first thing to check. The scanner I first tried, 0.33.2, stopped there even with the token set.

The terminal only lists what failed. For every requirement, passed ones too, [open the results](05-read-results.md).
