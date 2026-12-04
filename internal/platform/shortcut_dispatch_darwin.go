//go:build darwin

package platform

import pos "github.com/equalignorecase/Smurfy/internal/platform/os/darwin"

func findExeViaStartMenuShortcuts(entry PlatformEntry, exeName string) (string, bool) {
	return pos.FindExeViaShortcuts()
}
