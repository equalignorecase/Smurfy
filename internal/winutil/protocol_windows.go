//go:build windows

package winutil

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	protocolScheme       = "smurfy"
	legacyProtocolScheme = "tcno"
)

// IsProtocolRegistered reports whether the Smurfy URL scheme is registered.
func IsProtocolRegistered() bool {
	k, err := registry.OpenKey(registry.CLASSES_ROOT, protocolScheme, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue("URL Protocol")
	return err == nil
}

// RegisterProtocol points the Smurfy URL scheme at the executable.
func RegisterProtocol(exePath string) error {
	exePath = strings.TrimSpace(exePath)
	if exePath == "" {
		return fmt.Errorf("empty exe path")
	}
	if err := registerProtocol(protocolScheme, exePath); err != nil {
		return err
	}
	if ownsLegacyProtocol() {
		return registerProtocol(legacyProtocolScheme, exePath)
	}
	return nil
}

func registerProtocol(scheme, exePath string) error {
	k, _, err := registry.CreateKey(registry.CLASSES_ROOT, scheme, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	if err := k.SetStringValue("", "URL:Smurfy"); err != nil {
		return err
	}
	if err := k.SetStringValue("URL Protocol", ""); err != nil {
		return err
	}

	sub := scheme + `\shell\open\command`
	cmdKey, _, err := registry.CreateKey(registry.CLASSES_ROOT, sub, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer cmdKey.Close()

	cmd := fmt.Sprintf("\"%s\" \"%%1\"", exePath)
	return cmdKey.SetStringValue("", cmd)
}

// UnregisterProtocol removes the current scheme and any legacy scheme owned by Smurfy.
func UnregisterProtocol() error {
	if ownsLegacyProtocol() {
		_ = unregisterProtocol(legacyProtocolScheme)
	}
	return unregisterProtocol(protocolScheme)
}

func ownsLegacyProtocol() bool {
	key, err := registry.OpenKey(registry.CLASSES_ROOT, legacyProtocolScheme, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	label, _, err := key.GetStringValue("")
	return err == nil && (strings.EqualFold(label, "URL:Smurfy") || strings.EqualFold(label, "URL:V-Shift"))
}

func unregisterProtocol(scheme string) error {
	_ = registry.DeleteKey(registry.CLASSES_ROOT, scheme+`\shell\open\command`)
	_ = registry.DeleteKey(registry.CLASSES_ROOT, scheme+`\shell\open`)
	_ = registry.DeleteKey(registry.CLASSES_ROOT, scheme+`\shell`)
	return registry.DeleteKey(registry.CLASSES_ROOT, scheme)
}
