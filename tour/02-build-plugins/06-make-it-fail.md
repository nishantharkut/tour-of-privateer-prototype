# Make your check fail

Your plugin passes both requirements. That doesn't prove much yet, because a check that can never fail would pass too.

The first requirement, `TOUR-01.01`, says the project must name an owner. The plugin reads it from the config.

```yaml file=plugin/config.yml
services:
  myService1:
    plugin: local/TourPlugin
    policy:
      catalogs: ["tour-sample"]
      applicability: ["maturity-1"]
    vars:
      owner: octocat
      repo: hello
```

```sh tour:run requires=network,long-build
# tour:hide
export PATH="$HOME/.privateer/bin:$PATH"
# tour:show
pvtr run -c plugin/config.yml -l info
```

```text tour:expect
2 Passed, 0 Warnings, 0 Failed
```

**Try it.** Clear the owner, then run the plugin again.

```yaml file=plugin/config.yml
services:
  myService1:
    plugin: local/TourPlugin
    policy:
      catalogs: ["tour-sample"]
      applicability: ["maturity-1"]
    vars:
      owner: ""
      repo: hello
```

```sh tour:run exit=1 requires=network,long-build
# tour:hide
export PATH="$HOME/.privateer/bin:$PATH"
sed -i.bak 's/owner: octocat/owner: ""/' plugin/config.yml
# tour:show
pvtr run -c plugin/config.yml -l info
```

```text tour:expect
TOUR-01.01: owner is empty
1 Passed, 0 Warnings, 1 Failed
```

**It failed, and it says why.** `owner is empty` is the message you wrote in Go. Anyone who uses your plugin will read it.

That is the last lesson. Publishing a plugin is not covered here yet, so for that see the [Privateer plugin guide](https://privateerproj.com/how-to/build-a-plugin/).
