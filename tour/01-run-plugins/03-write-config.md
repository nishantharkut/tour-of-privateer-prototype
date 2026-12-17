# Write a config

The config is one file. It says what to check, which plugin checks it, and against which rules. `my-repo` is just a label. You will see it again as the name of the results folder.

```sh tour:run requires=network
cat > config.yml <<YAML
write-directory: results
targets:
  my-repo:
    plugin: openssf/github-repo
    vars:
      owner: "${TOUR_OWNER:-nishantharkut}"
      repo: "${TOUR_REPOSITORY:-tour-of-privateer-prototype}"
    policy:
      catalogs:
        - osps-baseline
      applicability:
        - Maturity Level 1
YAML
# tour:hide
grep -E 'owner:|repo:' config.yml
```

```text tour:expect
re: owner: "\S+"
re: repo: "\S+"
```

**Try it.** Type your own GitHub name and repository into the file, then copy it and save it as `config.yml`.

There is no token in this file on purpose. It is easy to commit a config by accident.

Now [run the scan](04-run-scan.md).
