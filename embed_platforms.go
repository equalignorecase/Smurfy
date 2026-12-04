package main

import (
	"github.com/equalignorecase/Smurfy/internal/platform"

	_ "embed"
)

//go:embed Platforms.json
var embeddedPlatformsJSON []byte

func init() {
	platform.SetEmbeddedPlatformsJSON(embeddedPlatformsJSON)
}
