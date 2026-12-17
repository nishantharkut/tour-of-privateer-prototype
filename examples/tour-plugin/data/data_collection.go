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
