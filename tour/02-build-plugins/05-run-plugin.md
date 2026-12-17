# Run the plugin

Save this config, install your plugin, and run it. Plugins you built yourself get the prefix `local/`.

```sh tour:run requires=network,long-build
# tour:hide
export PATH="$HOME/.privateer/bin:$PATH"
cat > plugin/config.yml <<'YAML'
services:
  myService1:
    plugin: local/TourPlugin
    policy:
      catalogs: ["tour-sample"]
      applicability: ["maturity-1"]
    vars:
      owner: octocat
      repo: hello
YAML
# tour:show
pvtr install --local ./plugin/TourPlugin
pvtr run -c plugin/config.yml -l info
```

```text tour:expect
2 Passed, 0 Warnings, 0 Failed
```

Keep the `-l info`. Without it `pvtr run` prints only errors, so a run where everything passes prints nothing at all.

Both requirements passed. Now [make one fail](06-make-it-fail.md).
