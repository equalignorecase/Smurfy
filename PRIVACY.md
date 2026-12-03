# Privacy Policy

[English](PRIVACY.md) · [Русский](PRIVACY.ru.md)

This privacy policy applies to **Smurfy**.

Please note: this project is licensed under the [GNU General Public License v3.0](LICENSE).

Please also note the [Disclaimer](DISCLAIMER.md) — also summarized at the end of this file.

This program will not transfer any information to other networked systems unless specifically requested by the user or the person installing or operating it.

This project works by moving files and registry keys that store user information for specific programs (in this fork, primarily Riot Client session data). It does not send those files, nor information from them, over the internet as part of a normal account switch. That data remains on your computer, usually within `%AppData%\V-Shift`, unless otherwise specified in settings.

However, the project may communicate over the internet in the following ways:

- Each launch, in these scenarios:
  - If the user has **Statistics collection** enabled **and** **Anonymous Statistics Sharing** enabled, their statistics will be submitted. See below.
  - If the user has **Check for updates** enabled: when the program is launched it checks for an update. This web request is logged through normal means by ISPs and similar parties — and may be used by the update endpoint as follows:
    - Your IP address may be used to derive a geographical region only as accurate as province or state.
    - This may be added to a global total for that region anonymously. It is not stored in any other personally identifying way beyond normal anonymized rolling access logs.
    - The current version you are using may also be submitted with this request, which also adds to a global total. This is again anonymous.
  - When optional **Game Stats** features are used. See below.
  - When optional platform features that fetch public profile data are used (for example public profile XML or similar endpoints for a platform still present in the codebase): VAC/status or avatar-style lookups may occur. Such features can be disabled in the relevant platform settings when available.
  - When the user leaves a rating after switching an account (Worked / Broken), optional free-text issue detail, or a feature suggestion.

Every web request from updates, data collecting, submission, and more can be turned off through **Offline Mode**.

**Offline Mode** and **Anonymous Statistics Sharing** can both be disabled before first launch through the installer when that option is offered.

Smurfy uses a client UI (WebView2 / similar) and a local backend. That local client–server link is not turned off by Offline Mode because it is required for the app to function. Through an incorrect firewall configuration this could be reachable from other computers on your network.

## Logs

There are a few types of logs that this program creates.

### Crash logs

Crash logs contain useful information for debugging and improving the program. When submitted (manually or via auto-submit in Settings), a crash report includes:

- Stack trace, error message, app version, and OS information.
- A pruned session action log (file and registry operations from the current run).
- Account usernames, IDs, and similar details are removed from uploaded logs as best as possible before they leave your PC.

### Session action log (in memory)

During each run the program keeps an in-memory log of file and registry operations (successes and failures). This log is not written to disk. It may be included when you submit a crash report, or when you report a switch issue and leave **Send log** checked in the feedback form.

This log is processed before submitting to replace usernames, account IDs, and similar values with anonymous placeholders. Even with best efforts, some account names or data may slip through this filter.

## Statistics

This is an optional feature. The user can have **Collect Statistics** enabled to view their own usage habits, but must also have **Share stats anonymously** enabled for submission to remote servers. Change your choice in Settings → Statistics & Sharing at any time. Your statistics can also be viewed with the button next to this option.

These statistics include:

- Operating system
- First and last launch date and time
- A randomly generated UUID for storage and updating this on the server. This is random and not personally identifiable unless you tell someone what yours is
- Number of times launched, crashed, accounts switched (total), games launched (total), unique days with accounts switched (total)
- The last time (if ever) your statistics were submitted
- Platform-specific information such as:
  - Your most used platform overall
  - For each platform: number of saved accounts, switches, unique days used, game shortcuts (including hotbar), games launched through Smurfy
  - Time spent visiting each platform in the app
  - Number of tags created and tagged accounts

This information is not intended to identify you personally.

It is used to improve the application overall (for example which platforms are used most) and may add to anonymous global totals.

## Game Stats

This is an opt-in feature on an account basis. When enabled for a compatible platform and you submit a username or account ID, Smurfy may open URLs defined by the bundled game-stats configuration to fetch information such as account rank.

The identifiers used are presented to you and often must be set manually before the feature works. Smurfy does not submit that account information elsewhere on the internet beyond those configured third-party lookups.

Your information will then be handled according to those third parties’ privacy policies and terms.

Collected display data (such as rank) may then be shown under the account in Smurfy.

Some lookups may go through a mirror API so that authenticated upstream keys are not required on every client. Traffic logs (IP, time, etc.) may exist as with any web request; the data source is indicated when you enable the relevant statistics.

## Disclaimer

All trademarks and materials are property of their respective owners and their licensors. This project is not affiliated with League of Legends, Legends of Runeterra, VALORANT, or Riot Games Inc., or any other companies or groups that this software may reference. This project should not be considered “official” or related to platforms mentioned. All it does is let you move files around on your computer.

I am not responsible for the contents of external links.

For the rest of the disclaimer, refer to the License ([GNU General Public License v3.0](LICENSE)) — see sections such as 15, 16, and 17, as well as GitHub’s summary on the license page.

See also: [DISCLAIMER.md](DISCLAIMER.md) · [README.md](README.md)
