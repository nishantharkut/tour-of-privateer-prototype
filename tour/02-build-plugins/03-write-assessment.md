# Write a check

A check is a Go function. It gets the data the plugin loaded and returns the result, the evidence in words, and how sure it is.

```go file=reusable_steps/tour.go
package reusable_steps

import (
	"fmt"

	"github.com/gemaraproj/go-gemara"

	"github.com/my-github-org/TourPlugin/data"
)

func OwnerIsSet(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	if p.Owner != "" {
		return gemara.Passed, fmt.Sprintf("owner is %q", p.Owner), gemara.High
	}
	return gemara.Failed, "owner is empty", gemara.High
}

func RepoIsSet(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	if p.Repo != "" {
		return gemara.Passed, fmt.Sprintf("repo is %q", p.Repo), gemara.High
	}
	return gemara.Failed, "repo is empty", gemara.High
}
```

```go file=data/data_collection.go
package data

import (
	"github.com/privateerproj/privateer-sdk/config"
)

// Payload is everything the steps may look at. The loader fills it once.
type Payload struct {
	Config *config.Config
	Owner  string
	Repo   string
}

// Loader reads the target's vars. It does all the reading so the steps stay pure.
func Loader(cfg *config.Config) (any, error) {
	return Payload{Config: cfg, Owner: cfg.GetString("owner"), Repo: cfg.GetString("repo")}, nil
}
```

```go file=evaluation_plans.go
package evaluation_plans

import (
	"github.com/gemaraproj/go-gemara"

	"github.com/my-github-org/TourPlugin/data"
	"github.com/my-github-org/TourPlugin/evaluation_plans/reusable_steps"
)

// TypedStep is the signature every step in this plugin uses. It receives the
// plugin's own data.Payload rather than an untyped any; the SDK's typed
// registration helpers (pluginkit.AddEvaluationSuiteTyped and
// ...TypedForAllCatalogs) adapt it to gemara.AssessmentStep. Always register
// through those helpers: wrapping a step in a local closure erases its
// function name from the evaluation log.
type TypedStep func(data.Payload) (gemara.Result, string, gemara.ConfidenceLevel)

var (
	// Add more entries here if other catalogs or catalog versions are adopted by the plugin
	// Then use pluginkit.AddEvaluationSuiteTyped to make these available to the user
	// Exported so package main can reference it. snake_case preserves the
	// catalog id's casing, and most ids are lowercase, so the Suite_ prefix
	// is what guarantees the identifier is exported.
	Suite_tour_sample = map[string][]TypedStep{
		// For best results, ensure every assessment id is represented in this map
		"TOUR-01.01": {
			/* The configuration MUST name an owner for the project.
			 */
			reusable_steps.OwnerIsSet,
		},
		"TOUR-02.01": {
			/* The configuration MUST name one repository.
			 */
			reusable_steps.RepoIsSet,
		},
	}
)
```

```sh tour:run requires=network
# tour:hide
example="${TOUR_ROOT:?set TOUR_ROOT to the tour checkout}/examples/tour-plugin"
cp "$example"/data/*.go plugin/data/
cp "$example"/evaluation_plans/reusable_steps/*.go plugin/evaluation_plans/reusable_steps/
plan=plugin/evaluation_plans/evaluation_plans.go
sed -i.bak -e '/"TOUR-01.01":/,/NotImplemented/s/NotImplemented/OwnerIsSet/' \
    -e '/"TOUR-02.01":/,/NotImplemented/s/NotImplemented/RepoIsSet/' "$plan"
grep -E 'OwnerIsSet|RepoIsSet' "$plan"
```

```text tour:expect
reusable_steps.OwnerIsSet
reusable_steps.RepoIsSet
```

Three files change inside `plugin/`. `tour.go` is new and holds the checks. `data_collection.go` reads the owner and repo once. In `evaluation_plans.go` you only swap each `NotImplemented` for the matching function.

An empty owner is a real failure, because the plugin looked and found nothing. If it could not look at all, return `NeedsReview` and say why.

Time to [build it](04-build-plugin.md).
