# Step 1 of 6: Run your first scan

You will install `pvtr`, add one plugin, and scan one of your own GitHub repositories. It takes about five minutes.

## 1. Install pvtr

```bash
/bin/bash -c "$(curl -sSL https://raw.githubusercontent.com/privateerproj/pvtr/main/install.sh)"
```

You should see `Checksum verified`, then a line saying where `pvtr` was installed. The installer then either offers to add that folder to your PATH or prints the line to add. Do that, then check:

```bash
pvtr version
```

Any number from 0.24.3 up is fine.

## 2. Add the scanner

```bash
pvtr install openssf/github-repo
```

This takes about 20 seconds and prints nothing while it downloads. It works when you see `Successfully installed openssf/github-repo:`. A few `Warning:` lines about catalogs may follow. You can ignore them.

## 3. Scan

Save this as `config.yml`, with your own GitHub user and repository name:

```yaml
write-directory: results
targets:
  my-repo:
    plugin: openssf/github-repo
    vars:
      owner: my-user
      repo: my-repo
    policy:
      catalogs:
        - osps-baseline
      applicability:
        - Maturity Level 1
```

```bash
PVTR_VARS_TOKEN=your_github_token pvtr run -c config.yml
```

The last line looks like `my-repo_osps-baseline: 15 Passed, 25 Warnings, 1 Failed, 41 Possible`. Your numbers will differ.

**About the exit code.** In runs on 14 December 2026, exit code 1 meant the scan finished and at least one control failed. It did not mean `pvtr` crashed. Exit code 3 meant the run could not start (it was a missing token). If you chain commands with `&&`, expect the chain to stop after a scan that has failures.

## Check yourself

How many controls passed for your repository? Find the number on the last line.

## Next

Step 2 reads the results file for a single control.

---
Notes for the reviewers of this prototype (not part of the step)
- Size: one command per action, with the output you should see right below it, and a time estimate where the wait is long.
- Interactivity: copy and paste into your own terminal. A hosted sandbox is a later question.
- Staying current: `tour-check.sh` runs these exact commands in a clean home directory and fails when the output stops matching. On 10 December the plugin that `pvtr install` gave a new user was 0.33.2, and the run failed with `missing required variables: [token]`. The two checks "plugin is later than 0.33.2" and "token is read from PVTR_VARS_TOKEN" would have failed then.
- The numbers in this step come from a run on 14 December 2026 (pvtr 0.26.0, plugin 0.34.0, Linux).
