package platform

import (
	"os/exec"
	"runtime"

	"github.com/equalignorecase/Smurfy/internal/winutil"
)

// Latest GitHub releases for this app (used by download links and update toasts).
const updateDownloadPageURL = "https://github.com/equalignorecase/Smurfy/releases/latest"

// OpenUpdateDownloadPage opens the latest GitHub release page in the default browser.
func (p *PlatformService) OpenUpdateDownloadPage() error {
	switch runtime.GOOS {
	case "windows":
		return winutil.Start("cmd.exe", []string{"/c", "start", "", updateDownloadPageURL}, winutil.StartOpts{})
	case "darwin":
		return exec.Command("open", updateDownloadPageURL).Start()
	default:
		return exec.Command("xdg-open", updateDownloadPageURL).Start()
	}
}
