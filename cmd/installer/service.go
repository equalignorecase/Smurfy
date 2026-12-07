package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	buildinfo "github.com/equalignorecase/Smurfy/build"
	"golang.org/x/sys/windows/registry"
)

const (
	appName        = "Smurfy"
	appExeName     = "Smurfy.exe"
	uninstExeName  = "Uninstall.exe"
	uninstallKey   = `Software\Microsoft\Windows\CurrentVersion\Uninstall\Smurfy`
	publisherName  = "equalignorecase"
	projectURL     = "https://github.com/equalignorecase/Smurfy"
)

type InstallerInfo struct {
	Version          string `json:"version"`
	DefaultDir       string `json:"defaultDir"`
	InstalledDir     string `json:"installedDir"`
	AlreadyInstalled bool   `json:"alreadyInstalled"`
	Mode             string `json:"mode"` // "install" or "uninstall"
}

type InstallOptions struct {
	InstallDir       string `json:"installDir"`
	DesktopShortcut  bool   `json:"desktopShortcut"`
	StartMenuShortcut bool  `json:"startMenuShortcut"`
}

type ProgressState struct {
	Phase   string `json:"phase"`   // "idle", "running", "done", "error"
	Percent int    `json:"percent"` // 0..100
	StepKey string `json:"stepKey"`
	Error   string `json:"error,omitempty"`
}

type InstallerService struct {
	mu       sync.RWMutex
	mode     string
	progress ProgressState
}

func NewInstallerService(uninstallMode bool) *InstallerService {
	mode := "install"
	if uninstallMode {
		mode = "uninstall"
	}
	return &InstallerService{
		mode:     mode,
		progress: ProgressState{Phase: "idle", Percent: 0},
	}
}

func (s *InstallerService) GetProgress() ProgressState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.progress
}

func (s *InstallerService) setProgress(phase string, percent int, stepKey, errMsg string) {
	s.mu.Lock()
	s.progress = ProgressState{
		Phase:   phase,
		Percent: percent,
		StepKey: stepKey,
		Error:   errMsg,
	}
	s.mu.Unlock()
}

func defaultInstallDir() string {
	localAppData := os.Getenv("LOCALAPPDATA")
	if strings.TrimSpace(localAppData) == "" {
		if home, err := os.UserHomeDir(); err == nil {
			localAppData = filepath.Join(home, "AppData", "Local")
		}
	}
	return filepath.Join(localAppData, "Programs", appName)
}

func readInstalledDir() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, uninstallKey, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	val, _, err := k.GetStringValue("InstallLocation")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(val)
}

func (s *InstallerService) GetInfo() InstallerInfo {
	ver := strings.TrimSpace(buildinfo.Version())
	if ver == "" {
		ver = "0.1.2"
	}
	installed := readInstalledDir()
	defDir := defaultInstallDir()
	if installed != "" {
		defDir = installed
	}
	return InstallerInfo{
		Version:          ver,
		DefaultDir:       defDir,
		InstalledDir:     installed,
		AlreadyInstalled: installed != "",
		Mode:             s.mode,
	}
}

func validateInstallDir(dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", fmt.Errorf("install directory cannot be empty")
	}
	cleaned := filepath.Clean(dir)
	if !filepath.IsAbs(cleaned) {
		return "", fmt.Errorf("install directory must be an absolute path")
	}
	return cleaned, nil
}

func stopRunningApp() {
	cmd := exec.Command("taskkill", "/IM", appExeName, "/F")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Run()
	time.Sleep(250 * time.Millisecond)
}

func createShortcut(lnkPath, targetPath, workingDir, description string) error {
	if err := os.MkdirAll(filepath.Dir(lnkPath), 0o755); err != nil {
		return err
	}
	esc := func(v string) string { return strings.ReplaceAll(v, "'", "''") }
	ps := fmt.Sprintf(
		"$ws = New-Object -ComObject WScript.Shell; $s = $ws.CreateShortcut('%s'); $s.TargetPath = '%s'; $s.WorkingDirectory = '%s'; $s.IconLocation = '%s,0'; $s.Description = '%s'; $s.Save()",
		esc(lnkPath), esc(targetPath), esc(workingDir), esc(targetPath), esc(description),
	)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", ps)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("create shortcut: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func desktopShortcutPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Desktop", appName+".lnk")
}

func startMenuShortcutPath() string {
	appData := os.Getenv("APPDATA")
	return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", appName+".lnk")
}

func copySelfAsUninstaller(destPath string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if strings.EqualFold(filepath.Clean(self), filepath.Clean(destPath)) {
		return nil
	}
	in, err := os.Open(self)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func registerUninstallEntry(installDir, exePath, uninstPath, version string, sizeBytes int64) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, uninstallKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	sizeKB := uint32(sizeBytes / 1024)
	if sizeKB == 0 {
		sizeKB = 30000
	}
	_ = k.SetStringValue("DisplayName", appName)
	_ = k.SetStringValue("DisplayVersion", version)
	_ = k.SetStringValue("Publisher", publisherName)
	_ = k.SetStringValue("URLInfoAbout", projectURL)
	_ = k.SetStringValue("DisplayIcon", exePath)
	_ = k.SetStringValue("InstallLocation", installDir)
	_ = k.SetStringValue("UninstallString", fmt.Sprintf(`"%s" --uninstall`, uninstPath))
	_ = k.SetDWordValue("EstimatedSize", sizeKB)
	_ = k.SetDWordValue("NoModify", 1)
	_ = k.SetDWordValue("NoRepair", 1)
	return nil
}

func (s *InstallerService) StartInstall(opts InstallOptions) error {
	dir, err := validateInstallDir(opts.InstallDir)
	if err != nil {
		return err
	}
	s.setProgress("running", 10, "step_stopping", "")

	go func() {
		stopRunningApp()

		s.setProgress("running", 35, "step_extracting", "")
		exePath := filepath.Join(dir, appExeName)
		written, err := extractPayload(embeddedPayloadGZ, exePath)
		if err != nil {
			s.setProgress("error", 35, "step_extracting", err.Error())
			return
		}

		s.setProgress("running", 65, "step_uninstaller", "")
		uninstPath := filepath.Join(dir, uninstExeName)
		if err := copySelfAsUninstaller(uninstPath); err != nil {
			s.setProgress("error", 65, "step_uninstaller", err.Error())
			return
		}

		s.setProgress("running", 80, "step_shortcuts", "")
		if opts.DesktopShortcut {
			_ = createShortcut(desktopShortcutPath(), exePath, dir, "Smurfy - Riot Games Account Switcher")
		}
		if opts.StartMenuShortcut {
			_ = createShortcut(startMenuShortcutPath(), exePath, dir, "Smurfy - Riot Games Account Switcher")
		}

		s.setProgress("running", 92, "step_registering", "")
		ver := s.GetInfo().Version
		if err := registerUninstallEntry(dir, exePath, uninstPath, ver, written); err != nil {
			s.setProgress("error", 92, "step_registering", err.Error())
			return
		}

		s.setProgress("done", 100, "step_complete", "")
	}()
	return nil
}

func (s *InstallerService) StartUninstall(removeUserData bool) error {
	installDir := readInstalledDir()
	if installDir == "" {
		if self, err := os.Executable(); err == nil {
			installDir = filepath.Dir(self)
		}
	}
	s.setProgress("running", 15, "step_stopping", "")

	go func() {
		stopRunningApp()

		s.setProgress("running", 40, "step_removing_shortcuts", "")
		_ = os.Remove(desktopShortcutPath())
		_ = os.Remove(startMenuShortcutPath())

		s.setProgress("running", 65, "step_removing_files", "")
		if installDir != "" {
			_ = os.Remove(filepath.Join(installDir, appExeName))
		}
		if removeUserData {
			if appData := os.Getenv("APPDATA"); appData != "" {
				_ = os.RemoveAll(filepath.Join(appData, "V-Shift"))
				_ = os.RemoveAll(filepath.Join(appData, "Smurfy"))
			}
		}

		s.setProgress("running", 85, "step_unregistering", "")
		_ = registry.DeleteKey(registry.CURRENT_USER, uninstallKey)

		// Schedule self-deletion of Uninstall.exe and empty install folder after exit.
		if self, err := os.Executable(); err == nil && strings.EqualFold(filepath.Base(self), uninstExeName) {
			cmdLine := fmt.Sprintf(`ping 127.0.0.1 -n 3 > nul & del /f /q "%s" & rmdir "%s"`, self, installDir)
			cmd := exec.Command("cmd.exe", "/c", cmdLine)
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
			_ = cmd.Start()
		}

		s.setProgress("done", 100, "step_uninstalled", "")
	}()
	return nil
}

func (s *InstallerService) LaunchInstalledApp(dir string) error {
	cleaned, err := validateInstallDir(dir)
	if err != nil {
		return err
	}
	exePath := filepath.Join(cleaned, appExeName)
	cmd := exec.Command(exePath)
	cmd.Dir = cleaned
	return cmd.Start()
}
