package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:ui
var uiAssets embed.FS

func main() {
	uninstallMode := false
	for _, arg := range os.Args[1:] {
		if strings.EqualFold(strings.TrimSpace(arg), "--uninstall") {
			uninstallMode = true
			break
		}
	}

	svc := NewInstallerService(uninstallMode)
	uiFS, err := fs.Sub(uiAssets, "ui")
	if err != nil {
		log.Fatal(err)
	}
	fileServer := http.FileServer(http.FS(uiFS))

	var wailsApp *application.App
	var win *application.WebviewWindow

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			fileServer.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/info":
			_ = json.NewEncoder(w).Encode(svc.GetInfo())
		case "/api/progress":
			_ = json.NewEncoder(w).Encode(svc.GetProgress())
		case "/api/browse":
			if wailsApp == nil {
				http.Error(w, `{"error":"not ready"}`, http.StatusServiceUnavailable)
				return
			}
			var req struct {
				Current string `json:"current"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			dlg := wailsApp.Dialog.OpenFile().
				SetTitle("Select Install Folder").
				CanChooseDirectories(true).
				CanChooseFiles(false)
			if req.Current != "" {
				dlg.SetDirectory(req.Current)
			}
			chosen, err := dlg.PromptForSingleSelection()
			if err != nil {
				_ = json.NewEncoder(w).Encode(map[string]string{"path": ""})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"path": chosen})
		case "/api/install":
			var opts InstallOptions
			if err := json.NewDecoder(r.Body).Decode(&opts); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}
			if err := svc.StartInstall(opts); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
		case "/api/uninstall":
			var req struct {
				RemoveUserData bool `json:"removeUserData"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			if err := svc.StartUninstall(req.RemoveUserData); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
		case "/api/launch":
			var req struct {
				Dir string `json:"dir"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			_ = svc.LaunchInstalledApp(req.Dir)
			_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
			if wailsApp != nil {
				wailsApp.Quit()
			}
		case "/api/window/minimize":
			if win != nil {
				win.Minimise()
			}
			_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
		case "/api/window/close":
			if wailsApp != nil {
				wailsApp.Quit()
			}
			_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
		default:
			http.NotFound(w, r)
		}
	})

	wailsApp = application.New(application.Options{
		Name:        "Smurfy Setup",
		Description: "Smurfy Installer",
		Assets: application.AssetOptions{
			Handler: handler,
		},
	})

	title := "Smurfy Setup"
	if uninstallMode {
		title = "Uninstall Smurfy"
	}

	win = wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            title,
		Width:            560,
		Height:           420,
		DisableResize:    true,
		Frameless:        true,
		BackgroundColour: application.NewRGB(11, 14, 20),
		URL:              "/",
	})
	win.Center()

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}
