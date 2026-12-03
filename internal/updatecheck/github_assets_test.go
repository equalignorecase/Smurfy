package updatecheck

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

func TestGitHubAssetMatcher_explicitWindowsExe(t *testing.T) {
	assets := []github.ReleaseAsset{
		{Name: "Smurfy.7z"},
		{Name: "Smurfy.exe.sig2"},
		{Name: "Smurfy.exe"},
		{Name: "Smurfy Setup.exe"},
	}
	req := updater.CheckRequest{Platform: "windows", Arch: "amd64"}
	if got := GitHubAssetMatcher(req, assets); got != 2 {
		t.Fatalf("got index %d, want 2 (Smurfy.exe)", got)
	}
}

func TestGitHubAssetMatcher_wailsConventionFallback(t *testing.T) {
	assets := []github.ReleaseAsset{
		{Name: "app-windows-amd64.zip"},
	}
	req := updater.CheckRequest{Platform: "windows", Arch: "amd64"}
	if got := GitHubAssetMatcher(req, assets); got != 0 {
		t.Fatalf("got index %d, want 0", got)
	}
}

func TestGitHubAssetMatcher_unknownPlatform(t *testing.T) {
	assets := []github.ReleaseAsset{{Name: "Smurfy-linux-amd64.tar.gz"}}
	req := updater.CheckRequest{Platform: "linux", Arch: "amd64"}
	if got := GitHubAssetMatcher(req, assets); got != 0 {
		t.Fatalf("got index %d, want 0 via DefaultAssetMatcher", got)
	}
}

func TestGitHubAssetMatcher_unmappedPlatformNoDefault(t *testing.T) {
	assets := []github.ReleaseAsset{{Name: "Smurfy.exe"}}
	req := updater.CheckRequest{Platform: "linux", Arch: "arm64"}
	if got := GitHubAssetMatcher(req, assets); got != -1 {
		t.Fatalf("got index %d, want -1", got)
	}
}

func TestGitHubAssetMatcher_prefersExeOverInstaller(t *testing.T) {
	assets := []github.ReleaseAsset{
		{Name: "Smurfy Setup.exe"},
		{Name: "Smurfy Installer.exe"},
		{Name: "Smurfy.exe"},
	}
	req := updater.CheckRequest{Platform: "windows", Arch: "amd64"}
	if got := GitHubAssetMatcher(req, assets); got != 2 {
		t.Fatalf("got index %d, want 2 (portable Smurfy.exe, not installer)", got)
	}
}
