package main

import (
	"embed"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/equalignorecase/Smurfy/internal/actionlog"
	"github.com/equalignorecase/Smurfy/internal/app"
	"github.com/equalignorecase/Smurfy/internal/appclient"
	"github.com/equalignorecase/Smurfy/internal/basic"
	"github.com/equalignorecase/Smurfy/internal/cli"
	"github.com/equalignorecase/Smurfy/internal/controllerinput"
	"github.com/equalignorecase/Smurfy/internal/crashlog"
	"github.com/equalignorecase/Smurfy/internal/ipc"
	"github.com/equalignorecase/Smurfy/internal/logredact"
	"github.com/equalignorecase/Smurfy/internal/platform"
	"github.com/equalignorecase/Smurfy/internal/security"
	"github.com/equalignorecase/Smurfy/internal/shortcuts"
	"github.com/equalignorecase/Smurfy/internal/tray"
	"github.com/equalignorecase/Smurfy/internal/winutil"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/trayicon.png
var trayIconPNG []byte

//go:embed updater-key.pub
var updaterPublicKey []byte

var (
	platformSvc   = &platform.PlatformService{}
	basicSvc      = basic.NewBasicService(platformSvc)
	controllerSvc = controllerinput.NewService()
	securitySvc   = security.NewService()
)

func init() {
	winutil.SetEmbeddedFrontendFS(assets)

	application.RegisterEvent[string]("navigate")

	application.RegisterEvent[app.ToastPayload]("toast")
	application.RegisterEvent[string](controllerinput.EventName)
	application.RegisterEvent[basic.AccountImagePatch](basic.AccountImageUpdatedEvent)
	application.RegisterEvent[string](platform.ActionBarStatusEvent)
	application.RegisterEvent[shortcuts.ListPayload](shortcuts.UpdatedEvent)
	application.RegisterEvent[shortcuts.FilesDroppedPayload](shortcuts.FilesDroppedEvent)
	application.RegisterEvent[platform.UpdateAvailablePayload](platform.AppUpdateAvailableEvent)
	application.RegisterEvent[bool](platform.UpdateCheckFailedEvent)
	application.RegisterEvent[platform.PlatformsJSONUpdatePayload](platform.PlatformsJSONUpdateFoundEvent)
	application.RegisterEvent[platform.PlatformsJSONUpdatePayload](platform.PlatformsJSONUpdatedEvent)
	application.RegisterEvent[platform.UserDataMoveProgressPayload](platform.UserDataMoveProgressEvent)

	platform.SetControllerSupportChangedHook(controllerSvc.SetEnabled)
	platform.SetPlatformLaunchers(nil, func(platformKey string) error {
		return basic.LaunchBasic(basic.FlowDeps{PS: platformSvc}, platformKey, nil)
	})
	platform.SetPlatformLaunchAs(nil, func(platformKey string, forceAdmin bool) error {
		return basic.LaunchBasicAs(basic.FlowDeps{PS: platformSvc}, platformKey, forceAdmin, nil)
	})
	security.SetStatusChangedHook(func() {
		if !security.AppLocked() {
			basic.SyncAllTrayKnownAccounts()
		}
		tray.RefreshMenuIfSet()
	})
	app.RegisterStartupAccountCounts()
}

func main() {
	exeDir, err := platform.ResolveExeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "exe dir:", err)
		os.Exit(1)
	}
	argv := os.Args[1:]
	if err := cli.RejectRetiredSteamShortcuts(argv); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if !cli.MayRunWithoutSingleton(argv) {
		release, running, err := winutil.TryAcquireSingleton()
		if err != nil {
			fmt.Fprintln(os.Stderr, "singleton:", err)
			os.Exit(1)
		}
		if running {
			if err := ipc.ForwardArgs(argv); err != nil {
				fmt.Fprintln(os.Stderr, "another instance is running; IPC forward failed:", err)
				os.Exit(1)
			}
			return
		}
		defer release()
		winutil.RegisterSingletonReleaser(release)
	}
	if err := platform.InitDataPaths(exeDir); err != nil {
		fmt.Fprintln(os.Stderr, "init data paths:", err)
		os.Exit(1)
	}
	security.CleanupTransientState()

	idx, idxErr := cli.LoadPlatformIndex()
	idxPtr := idx
	if idxErr != nil {
		log.Printf("cli platforms index: %v", idxErr)
		idxPtr = nil
	}

	parsed, err := cli.Parse(argv, idxPtr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	lvl := app.ResolvedLogLevel(parsed)
	slog.SetDefault(slog.New(logredact.NewHandler(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lvl}))))
	actionlog.Init()

	startupSettings, _ := loadStartupSettings()
	syncOfflineModeFromSettings(startupSettings)
	defer crashlog.CaptureFatal()

	if parsed.Kind == cli.KindHelp || parsed.Help {
		fmt.Print(cli.HelpText())
		os.Exit(0)
	}

	disp := &app.Dispatch{
		BasicSvc:    basicSvc,
		PlatformSvc: platformSvc,
	}

	if parsed.IsListCommand() {
		winutil.AttachParentConsole()
		if err := disp.RunList(parsed, idx); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	platform.RunUserDataMoveCleanup(exeDir, parsed.UserDataMoveFrom, parsed.UserDataMoveTo)

	if parsed.NeedsHeadlessMutex() {
		winutil.AttachParentConsole()
		if herr := disp.RunHeadless(parsed); herr != nil {
			fmt.Fprintln(os.Stderr, herr)
			os.Exit(1)
		}
		os.Exit(0)
	}

	app.RunGUI(app.RunGUIParams{
		Parsed:           parsed,
		GuiSettings:      startupSettings,
		Services:         serviceList(),
		Dispatch:         disp,
		StartupToast:     parsed.StartupToast,
		EmbeddedAssets:   assets,
		TrayIconPNG:      trayIconPNG,
		UpdaterPublicKey: updaterPublicKey,
	})
}

func serviceList() []application.Service {
	return []application.Service{
		application.NewService(&FilesystemService{}),
		application.NewService(platformSvc),
		application.NewService(controllerSvc),
		application.NewService(basicSvc),
		application.NewService(securitySvc),
		application.NewService(shortcuts.NewService(platformSvc)),
	}
}

func loadStartupSettings() (platform.AppSettings, error) {
	d, err := platform.ResolveExeDir()
	if err != nil {
		return platform.AppSettings{}, err
	}
	return platform.LoadAppSettings(d)
}

func syncOfflineModeFromSettings(s platform.AppSettings) {
	appclient.SetOfflineMode(s.OfflineMode)
}
