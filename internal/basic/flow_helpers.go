package basic

import (
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/equalignorecase/Smurfy/internal/platform"
	"github.com/equalignorecase/Smurfy/internal/winutil"
)

func logFlow() *slog.Logger {
	return slog.Default().With("component", "basic-flow")
}

// loginFilesKeys returns LoginFiles keys in a stable order.
// longerFirst=true deletes nested paths before parents; false restores parents first.
func loginFilesKeys(loginFiles map[string]string, longerFirst bool) []string {
	keys := make([]string, 0, len(loginFiles))
	for k := range loginFiles {
		keys = append(keys, k)
	}
	sort.SliceStable(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			if longerFirst {
				return len(keys[i]) > len(keys[j])
			}
			return len(keys[i]) < len(keys[j])
		}
		return keys[i] < keys[j]
	})
	return keys
}

// logLoginFilesOrder emits the iteration order of LoginFiles for the given
// caller. Used to diagnose non-deterministic restore/save order across runs.
func logLoginFilesOrder(caller string, fc FlowContext) {
	keys := loginFilesKeys(fc.Descriptor.LoginFiles, false)
	logFlow().Debug("LoginFiles iteration order", "caller", caller, "order", keys)
}

func finishActionBarStatus(err *error) {
	if err != nil && *err != nil {
		platform.EmitActionBarStatusI18n("Status_FailedLog")
		return
	}
	platform.EmitActionBarStatus("")
}

func emitUpdatingFileStatus(path string) {
	file := strings.TrimSpace(filepath.Base(path))
	if file == "." || file == string(os.PathSeparator) {
		file = ""
	}
	if file == "" {
		file = strings.TrimSpace(path)
	}
	if file == "" {
		platform.EmitActionBarStatusI18n("Status_CopyingFiles")
		return
	}
	platform.EmitActionBarStatusI18nVars("Status_UpdatingFile", map[string]string{"file": file})
}

func wrapNeedsAdminIfPermission(err error) error {
	if err == nil || winutil.IsNeedsAdmin(err) {
		return err
	}
	if os.IsPermission(err) || strings.Contains(strings.ToLower(err.Error()), "access is denied") {
		return winutil.NewNeedsAdminError(err.Error())
	}
	return err
}
