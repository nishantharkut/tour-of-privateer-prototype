# Install Privateer

Privateer's command is called `pvtr`. Make an empty directory and stay in it for the whole tour. On Windows, use WSL.

```sh tour:run timeout=120s requires=network
curl -fsSL https://raw.githubusercontent.com/privateerproj/pvtr/main/install.sh -o install-pvtr.sh
bash install-pvtr.sh
export PATH="$HOME/.privateer/bin:$PATH"
pvtr version
```

```text tour:expect
Checksum verified
re: (?m)^[0-9]+\.[0-9]+\.[0-9]+
```

The installer puts `pvtr` in `~/.privateer/bin`. The `export` line lets this terminal find it, so add that line to your shell profile if you plan to keep `pvtr`. You need version 0.24.3 or later.

`pvtr` can't check anything by itself. For that it needs a plugin, so [install the GitHub scanner](02-install-scanner.md).
