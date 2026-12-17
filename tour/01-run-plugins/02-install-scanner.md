# Install the GitHub scanner

This plugin checks a GitHub repository. The install took about 20 seconds when I ran it and printed nothing for most of that time, so leave it alone.

```sh tour:run timeout=120s requires=network
# tour:hide
export PATH="$HOME/.privateer/bin:$PATH"
# tour:show
pvtr install openssf/github-repo
pvtr list
```

```text tour:expect
Successfully installed openssf/github-repo:
re: github-repo:(0\.(3[4-9]|[4-9][0-9]|[1-9][0-9]{2,})\.[0-9]+|0\.33\.([3-9]|[1-9][0-9]+)|[1-9][0-9]*\.[0-9]+\.[0-9]+)\b
re: openssf/github-repo\s*\|[^|]+\|\s*true\s*\|
```

`pvtr list` shows it with `true` under Installed. The warnings about missing catalogs don't matter, because the plugin carries its own copies.

The version does matter. Scanner 0.33.2 and older can't read your token from the environment.

The plugin still doesn't know which repository to look at. That goes in [the config](03-write-config.md).
