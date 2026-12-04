package app

import (
	"strings"

	"github.com/equalignorecase/Smurfy/internal/basic"
	"github.com/equalignorecase/Smurfy/internal/platform"
	"github.com/equalignorecase/Smurfy/internal/security"
)

// RegisterStartupAccountCounts wires per-platform account totals for GetStartup skeleton hints.
func RegisterStartupAccountCounts() {
	platform.SetStartupAccountCountResolver(resolveStartupAccountCounts)
	platform.SetStartupTagCountResolver(resolveStartupTagCounts)
}

func resolveStartupAccountCounts(platformNames []string, _ bool) map[string]int {
	out := make(map[string]int, len(platformNames))
	if security.AppLocked() {
		return out
	}
	for _, name := range platformNames {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		out[name] = basic.CountSavedAccounts(name)
	}
	return out
}

func resolveStartupTagCounts(platformNames []string, _ bool) map[string]platform.PlatformTagCountInfo {
	out := make(map[string]platform.PlatformTagCountInfo, len(platformNames))
	if security.AppLocked() {
		return out
	}
	for _, name := range platformNames {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		out[name] = platform.PlatformTagCountInfo{
			TagCount:           basic.CountTags(name),
			TaggedAccountCount: basic.CountTaggedAccounts(name),
		}
	}
	return out
}
