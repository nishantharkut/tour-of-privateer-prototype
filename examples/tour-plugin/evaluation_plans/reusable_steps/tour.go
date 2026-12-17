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
