# M8 validation record

This records what was checked automatically for 0.43.1 on 2026-12-16, and what only a person can check. Passing automated checks is not household testing. Joseph signs off M8 on real devices.

**0.49.0 (new setup: where, parent account, features, then children or classes; Android 0.40.0), 2026-12-16:** `go test -race ./...` with PostgreSQL, `go vet` for Linux, Windows and Mac, the web build and all 9 Playwright tests were rerun and pass. New tests check that turned-off features stay off on the server too (watch together, YouTube, lessons, fun facts and games), that only a signed-in parent with an account can change them, and that the app menu entry is made and removed. The Linux computer app was built and `scripts/desktop-smoke.sh` passed, including the app menu entry and a real FFmpeg download after the parent confirmed. The whole setup was clicked through in the built Linux app for both home and classroom and photographed. Only on GitHub's machines: the Android build, its tests and lint (including the TV finding a computer whose address changed), and the Windows and Mac smoke tests (Start menu shortcut, Applications entry). Not run on a real TV, Windows PC or Mac.

**0.48.0 (FFmpeg on the parent's say-so, home or classroom), 2026-12-16:** `go test -race ./...` with PostgreSQL, `go vet` for Linux, Windows and Mac, the web build and all 9 Playwright tests were rerun and pass. New tests check that FFmpeg stays missing until a signed-in parent confirms, that setup is told the build, its GPL version 3 license and its source link, and that no Apple silicon (nonfree) file can be fetched. Another checks that the home or classroom answer needs a parent sign-in, refuses other values, and survives a restart; the first browser test chooses **At home**, checks that **Classroom lessons** and the **Classroom** profile type are gone, then switches to **In a classroom** and checks they're back. `scripts/desktop-smoke.sh` ran the Linux build with no FFmpeg on the PATH: FFmpeg stayed missing until the confirm call, then the real download from GitHub, a scan, stop, open again and remove. The FFmpeg builds' versions and licenses were read from the files themselves. Not run: a real Apple silicon Mac (Rosetta) or Windows PC.

**0.47.0 (TV links to the computer app), 2026-12-16:** `go vet` and the Go tests were rerun. The TV's trust code (`ServerTrust.java`) was compiled and run here on plain Java against the running computer app: the right code pinned the computer's exact certificate fingerprint, a wrong code got the "code didn't match" message, no code asked for one, and the pinned check refused a different certificate. Its proof matches the Go side's fixed test values. The Robolectric tests in `ServerTrustTest.java`, the Android build and lint run only in CI. Not run: a real TV, a real phone scanning the QR code, or discovery on real Wi-Fi.

**0.46.0 (background computer app), 2026-12-16:** `go test -race ./...` with PostgreSQL, `go vet` for Linux, Windows and Mac, the web build and Playwright were rerun. New tests check the FFmpeg download against a stand-in server (a good download, a file that doesn't match its checksum, a broken link), that only the computer itself can change start-up, stop or remove FamilyTV, that quitting needs the control token, the TV pairing proof against fixed values, the certificate being kept, and the Wi-Fi announcement packets. `scripts/desktop-smoke.sh` ran the Linux build with no FFmpeg on the PATH: double-click install, start-up entry, HTTPS health, the real FFmpeg download from GitHub, a scan, stop, open again and remove. CI runs the same on Windows and Mac. Not run: a real Windows PC or Mac, a restart, the firewall or local-network prompts, or a TV finding the computer on real Wi-Fi.

**0.45.0 (computer app), 2026-12-16:** `go test -race ./...` with PostgreSQL, `go vet` for Linux, Windows and Mac, the web build and Playwright were rerun. New tests check that only the computer itself can create the parent account, choosing the videos folder, serving the built-in pages, finding FFmpeg in its own folder and that a scan asks for a folder first. `scripts/desktop-smoke.sh` started the Linux build with an empty settings folder and ran setup, folder choice, a scan that found the test video, and a restart that kept the folder. CI runs the same check on Windows and Mac. Not run: the app on a real Windows PC or Mac, with SmartScreen, Gatekeeper or a firewall prompt, or from a phone.

**0.44.0 (shipped fact library), 2026-12-16:** `go test ./...` with PostgreSQL 16, with and without `-race`, `go vet`, the web build and all 9 Playwright tests with axe were rerun and pass. New tests check that every shipped fact is valid with an https source, that no fact repeats, that starter facts keep their game questions and that subjects take turns when facts are picked. The Compose smoke test, the LukerPlus-like run and setup.sh weren't rerun for this version; nothing they cover changed.

## Checked automatically

| Area | What ran | Result |
| --- | --- | --- |
| Server logic and security | `go test ./...` with PostgreSQL 17 and `go vet ./...`. Covers parent-only endpoints, login and PIN attempt limits, approval enforcement, revocation, session deadlines, screen pairing, starting any child on a screen, watch-together approvals, fun facts and lessons, parent-sent games, YouTube downloads (with a stand-in for yt-dlp), fact pictures (file checks, who can see them, picture games). | Pass, also with `-race` |
| Dashboard and child viewer | Playwright with axe (WCAG 2.2 AA rules) on first-run setup (each of the eight steps), dashboard, child viewer, all four games sent from the parent's controls, adding from YouTube, the fact picture form, classroom presenter and a watch-together screen. Covers keyboard focus, reduced motion, no page overflow and touch playback after rotation. | 9 of 9 pass, no axe violations |
| Household install | `scripts/compose-smoke.sh` against a local build of the image: PostgreSQL over a private socket, recursive scan of nested folders, duplicate skipped, new videos stay unapproved, folder selection, container recreation, backup and restore into a fresh database. | Pass |
| LukerPlus-like run | Compose with `.env` set to port 8095 and a nested media folder: create the account with a PIN, add two children and a watch-together group, scan, approve, pair a named screen, start the group from the screen with the PIN, restart the API. | Pass. The group, its members and the screen's choice survived the restart. |
| One-command setup | `scripts/setup-test.sh` runs `./setup.sh` without starting anything: `.env` is written, other settings are kept, a second run changes only what changed, and a missing folder stops it with a plain message. | Pass (here and in CI) |
| yt-dlp in the image | CI builds the Alpine image and `compose-smoke.sh` runs `yt-dlp --version` and checks `/downloads` is writable. | Pass in CI for 0.41.0 and 0.42.0 |
| Snap Docker override | Compose renders `compose.snap.yaml` with `no-new-privileges` kept and only the API container changed. Checked in `compose-smoke.sh`. | Pass (configuration only) |
| Android | CI runs unit tests (Robolectric), release unit tests, a debug build and lint. | See the CI run for the commit |

The local Docker image is built from the same Go binary and web build but on Ubuntu instead of Alpine, because this sandbox can't reach Alpine's package mirror. CI builds the real image.

## Not checked here

- A dependency vulnerability scan (npm audit, govulncheck). Neither ran in this session.
- Downloading from the real YouTube. Tests use a stand-in for yt-dlp, so whether YouTube lets the server download, and which videos fail, is untested.
- Any physical device: phone, tablet, Android TV remote, screen reader, captions on a TV.
- The real LukerPlus host, including Snap Docker (issue #3) and scans of the real library (issue #2).
- Family usability: whether setup and daily use make sense to a parent and child who haven't seen FamilyTV.
- An independent security review and a child-privacy review (see `SECURITY.md`).

## Decisions recorded

- A watch-together group shows only what every child may watch unless a parent picks "any child". This is the safer default for siblings of different ages.
- A screen that allows starts shows the household's child names and avatars before the PIN is entered. Screens are already paired by a parent, so this only reaches household screens.
