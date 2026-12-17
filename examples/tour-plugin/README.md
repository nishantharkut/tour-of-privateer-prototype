# Sample Privateer plugin

This module contains the finished plugin from the [build topic](../../tour/02-build-plugins/01-write-catalog.md). Its loader reads the configured owner and repository. Its two assessments report whether those values are set. It embeds `tour-sample.yaml` in the binary.

From this directory, with Go 1.27.4 or later available, run these commands.

```sh
go test ./...
go build -o TourPlugin .
./TourPlugin debug --target myService1 -c config.yml -l info
```

The module uses the dependency versions from the scaffold generated during the walkthrough. When those dependencies are already cached, the build and tests can run with `GOPROXY=off GOFLAGS=-mod=mod`. The root module contains the checker and has its own build and test commands.

To start from a fresh scaffold with the same module path, generate it from `tour-sample.yaml` with the service name `TourPlugin` and organization `my-github-org`. Copy the loader, assessment steps, test, and config as shown in the [assessment step](../../tour/02-build-plugins/03-write-assessment.md).
