.PHONY: test lint tour site

test:
	go test ./...

lint:
	@files=$$(gofmt -l .) && test -z "$$files" || { printf '%s\n' "$$files"; exit 1; }
	go vet ./...

tour:
	go run ./cmd/tourcheck run -map-github-token tour/01-run-plugins

# Build the website from the recorded local run. Open site/index.html.
site:
	go run ./cmd/tourcheck site -results results/local-run.json -out site tour
