package platform

import (
	"github.com/equalignorecase/Smurfy/internal/crashlog"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	PlatformsJSONUpdateFoundEvent = "platforms-json-update-found"
	PlatformsJSONUpdatedEvent     = "platforms-json-updated"
)

type PlatformsJSONUpdatePayload struct {
	Version string `json:"version"`
}

func emitPlatformsJSONUpdateFound(version string) {
	app := application.Get()
	if app == nil {
		return
	}
	_ = app.Event.Emit(PlatformsJSONUpdateFoundEvent, PlatformsJSONUpdatePayload{Version: version})
}

func emitPlatformsJSONUpdated(version string) {
	app := application.Get()
	if app == nil {
		return
	}
	_ = app.Event.Emit(PlatformsJSONUpdatedEvent, PlatformsJSONUpdatePayload{Version: version})
}

func runLaunchPlatformsJSONCheck(exeDir string) {
	// Riot-only fork: never pull the upstream multi-platform Platforms.json.
	defer crashlog.Capture()
	_ = exeDir
}
