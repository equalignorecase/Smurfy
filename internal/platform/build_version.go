package platform

import (
	buildinfo "github.com/equalignorecase/Smurfy/build"
)

func appVersionFromBuildConfig() string {
	return buildinfo.Version()
}
