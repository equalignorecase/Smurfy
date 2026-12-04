package cli

// HelpText returns CLI usage for console / --help.
func HelpText() string {
	return `Smurfy — CLI

Swap (Riot):         +r:<uniqueId>
                     +riot:<uniqueId>
                     +riotgames:<uniqueId>
                     smurfy://r:<uniqueId>

Extra argv for Riot Client after swap/launch from CLI or shortcuts:
                     +r:<id> --any-extra-flag
                     (any token that is not a Smurfy flag, +swap, logout, or a GUI page name)

Swap & launch game shortcut:
                     +r:<uniqueId> --run-shortcut=<urlEncodedFile.lnk>
                     (launches cached .lnk/.url after swap; resolves Desktop / Start Menu if cache missing)

Open GUI:            Riot Games
                     --page=Riot Games

Logout:              logout[:Riot Games[:<accountId>]]

List:                --list-platforms
                     --list-accounts
                     --list-accounts=Riot Games
                     --list-accounts=r
                     --json        JSON instead of plain text (use with list flags only)

Other:               -h, --help    Show this help
                     -v, --verbose Debug logging (same as --log-level=debug)
                     --log-level=  Logging: debug, info, warn, error (app + Wails; default info)
                     -tray, --tray Start with the main window hidden (tray / background)

Protocol:            smurfy://...    Same commands as CLI (registered on Windows)
`
}
