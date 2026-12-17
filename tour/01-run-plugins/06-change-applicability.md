# Change the maturity level

The baseline has three maturity levels, and your config asks for level 1. Requirements above that level are not judged.

```yaml file=config.yml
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
```

```sh tour:run exit=0,1 timeout=120s requires=network
# tour:hide
export PATH="$HOME/.privateer/bin:$PATH"
# tour:show
pvtr run -c config.yml
```

```text tour:expect
re: my-repo_osps-baseline: [0-9]+ Passed, [0-9]+ Warnings, [0-9]+ Failed, ([0-9]+ Not Applicable, )?[0-9]+ Possible
```

**Try it.** Change the level to 2 and scan again. Compare the `Failed` count in the last line.

```yaml file=config.yml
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
        - Maturity Level 2
```

```sh tour:run exit=0,1 timeout=120s requires=network
# tour:hide
export PATH="$HOME/.privateer/bin:$PATH"
sed -i.bak 's/Maturity Level 1/Maturity Level 2/' config.yml
# tour:show
pvtr run -c config.yml
```

```text tour:expect
re: my-repo_osps-baseline: [0-9]+ Passed, [0-9]+ Warnings, [0-9]+ Failed, ([0-9]+ Not Applicable, )?[0-9]+ Possible
```

**Level 2 asks for more.** More requirements are judged now, so more of them can fail.

Watch the spelling. Scanner 0.34.0 skips everything for a level that doesn't exist and still exits `0`, which looks like a perfect score. Plugins built on a newer SDK stop with an error instead.

So far you used someone else's plugin. Next, [build your own](../02-build-plugins/01-write-catalog.md).
