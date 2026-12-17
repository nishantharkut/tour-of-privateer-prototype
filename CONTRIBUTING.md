# Contributing

Fixes to a lesson are the most useful contribution, especially when a Privateer release breaks one.

## Change a lesson

Lessons are Markdown files in `tour/`. The [tour guide](tour/README.md) explains the format. Each lesson has one idea, one example and about 50 to 90 words.

Run the lesson before you send it. Lessons build on each other, so pass the whole topic:

```sh
go build ./cmd/tourcheck
./tourcheck run -map-github-token -env TOUR_OWNER=your-owner -env TOUR_REPOSITORY=your-repo tour/01-run-plugins
```

To check both topics, pass `tour` instead and add `-env TOUR_ROOT="$PWD"`.

## Change the code

Run `make lint test`, and `make site` to look at the website. Add a test for a bug you fix.

## Dependencies

`tourcheck` and the website generator use only the Go standard library, and the website loads nothing from other servers. Please keep it that way. The sample plugin in `examples/tour-plugin` follows the versions that Privateer's plugin generator picks.

## Report a problem

Open an issue with the lesson, the `pvtr version` output and what you saw. For security problems, follow the [security policy](SECURITY.md).
