# Build the plugin

The first build is slow. It pulled 433 modules and about 516 MB for me. After that a rebuild takes under a second.

```sh tour:run timeout=15m requires=network,long-build
go -C plugin mod tidy
go -C plugin build -o TourPlugin .
go -C plugin test ./...
```

```text tour:expect
re: (?m)^ok\s+\S+/evaluation_plans/reusable_steps\b
```

If Go says `go.mod requires go >= ...`, your Go is older than the template wants. Recent versions download the right one unless `GOTOOLCHAIN` is set to `local`.

You have a working plugin. Now [run it](05-run-plugin.md).
