# Changelog

Versions follow `web/package.json`. History before 0.35.0 is in HANDOFF.md.

## [0.55.0] — 2026-12-17
Fixes from Joseph's test of the 0.54.0 .deb, and his new asks.
### Fixed
- **Add did nothing in setup.** The YouTube box sat inside setup's own form, so pressing **Add** reloaded the page. It no longer does.
- **The YouTube box in setup** runs full width under its label, with **Add** under it.
### Changed
- **No limit of 50 links.** Paste or load any number (up to 1,000 at a time); they all wait their turn and download one at a time.
- **One progress bar** for everything added, like **Downloading 13 of 60**, with how many were added, how many are waiting, the video downloading now and its time left, in place of a row per video. Links that didn't work are listed under **Show the ones that didn't work**.
- **Skipped lines are summed up** in one line (**Skipped 3 lines**), with the reasons grouped under **Why**, not one error per link.
- **Every video added from YouTube is approved for every child** as soon as it downloads, since the parent picked the links. A child added later is approved for them too, and videos added from YouTube before 0.55.0 are approved for every child once, when Montessori starts. The **Who can watch these?** ticks are gone. A parent can still take a video away from a child in its review.
- **Ages younger than Kindergarten:** a child can be **Toddler (ages 1–2)**, **Preschool (age 3)** or **Pre-K (age 4)**. They get the fun facts made for Kindergarten, the youngest the fact library goes. The field is now **Age or grade**, and setup asks each child's age.
- **Better subject guesses.** Words with another meaning, like "shapes" in "How Sesame Street Shapes Generations", count only half, so one of them alone no longer picks a subject.
### Added
- **The YouTube rights notice is a tick box** a parent ticks once, before the first download: **I have the right to keep these videos.**
- **Add from a .txt file.** Montessori takes every YouTube link in the file, whatever else it holds.
- `GET /api/media/youtube` returns `batch` (total, finished, failed, added, skipped and up to 100 problems) and `rights_accepted`. `POST` takes `accept_rights`, and answers `needs_rights` until the box has been ticked once.

## [0.54.0] — 2026-12-17
Joseph asked to rename everything to Montessori.
### Changed
- **The rest of the rename.** The GitHub repository is now `JPLuker/Montessori`, the Go module `github.com/JPLuker/Montessori/backend`, the Android app id `com.jpluker.montessori`, the Linux package `montessori` (program in `/usr/lib/montessori`, command `montessori`), the computer app's program `Montessori`, its data folder `Montessori`, its files `montessori.json`, `montessori.log` and `montessori-cert.pem`, settings `MONTESSORI_*`, the health check's service name, the control header, the Wi-Fi service type `_montessori._tcp`, cookies and the guide's address (jpluker.github.io/Montessori).
- **Upgrading from FamilyTV.** Installing the `montessori` package removes `familytv`. The computer app stops a running FamilyTV copy, moves its folder and files to the new names (profiles, settings and certificate are kept), keeps downloaded FFmpeg, and removes the old program, app menu, autostart, Start menu, Run and launch agent entries. `FAMILYTV_*` settings in `.env` files and services still work.
- **TVs need the new Android app** and pairing again: the new app id installs beside the old one, which can be uninstalled.
- **Kept on purpose:** the Docker Compose project name (now pinned as `familytv`), database, user and volumes, and the `familytv_household` table, so LukerPlus keeps its data; the outside fact library's `familytv-fun-facts` format.

## [0.53.0] — 2026-12-17
Fixes from Joseph's test of the 0.52.0 .deb, and his new asks.
### Changed
- **FamilyTV is now called Montessori** everywhere people see it: the dashboard, setup, the child's screen, the installed app's menu entry, the TV app's name and messages, the guides and the docs. The repository, the `familytv` package and program names, data folders and `FAMILYTV_*` settings are unchanged so existing installs and paired TVs keep working.
- **Setup no longer asks you to name a screen.** After the PIN it goes straight to how you'll watch. Once a screen links, setup finishes.
- **YouTube without a folder.** When YouTube is on, the folder page says an empty folder is fine and offers **I’ll only use YouTube**, and an empty scan offers **Add from YouTube** instead of telling you to pick another folder. Setup has its own YouTube page.
- **YouTube imports show what's happening:** the video's title (not the link), a progress bar with percent and time left, **Video 3 of 12** for playlists, and clear **Waiting**, **Downloading**, **Adding to your library**, **Added** and **Didn’t work** states.
- **Paste many YouTube links at once.** The box takes a whole list, one per line (up to 50). Lines that aren't YouTube links are listed as skipped, with why. Up to 50 links can wait at once (was 5).
- **Videos you add are approved as you add them.** Choose who can watch (every child is ticked) before you press **Add**. Leave nobody ticked to approve later.
- **A waiting-videos card** at the top of Videos, with **Approve all** for the children you pick, and **All / Waiting / Approved** filters on the video list, so approved videos leave the waiting list.
- **Review puts "Who can watch this?" first** and warns when nobody is ticked. The button says **Save and approve** or **Save without approving**, so saving never leaves a video waiting by surprise.
- **The subject is guessed from the title** for more topics (cooking, space, dinosaurs, ocean, weather, languages, machines, feelings and others). You can still change it.
- **The player is pause only**, on the web and in the Android TV app: no seeking, skipping, rewinding or speed change. A big pause button sits on the video.
- **The ending screen is an ending.** It no longer turns into a PIN form; a screen goes back to **Ready when you are** only after an hour or when a parent starts a session.
### Added
- **Start watching on this screen.** When a screen allows it, **Ready when you are** lets a grown-up pick who's watching and for how long (one video, 30 minutes or an hour) and type the parent PIN, or the parent password when no PIN is set.
- **The child's screen can be kept as an app.** `/watch` has its own app manifest and offline page, and **Keep Montessori on this screen** explains how to add it to the home screen. Browsers only offer a full install over HTTPS or on the computer itself; on the home network's plain address it's a home-screen shortcut.
- `POST /api/media/youtube` takes `links` (a list) as well as `link`, and `profiles` to approve for.
- `POST /api/watch/device/start` takes `password`, `mode` (`one_video` or `duration`) and `minutes` (5 to 240).

## [0.52.0] — 2026-12-17
Fixes from Joseph's test of the 0.51.0 .deb.
### Changed
- **A new folder picker.** Places on the computer are on the left (Videos, Downloads, the home folder and each drive), folders on the right, and every folder shows how many videos it holds, so the right one stands out. Drives show their label and size, and a drive with no label is called **Drive without a name** instead of a machine id like `wwn-0x5000…`. Looking around saves nothing until **Use this folder (N videos)**. Setup now has one folder page instead of two, and the dashboard shows the folder by name with **Change folder**. New `GET /api/media/browse`.
- **The TV step in setup starts with how you'll watch:** **In a web browser** (easiest), **With the FamilyTV app on a TV**, or **Set this up later**. It no longer asks for a TV's name before there is one; the name is asked after the screen links.
- **The app path explains how to get FamilyTV onto a TV:** it isn't in app stores yet, so the page walks through downloading the test app, copying it to the TV, installing it and choosing **A child's screen**, then shows the code.
- **The browser path is back:** a link and QR code for the child's screen, with **Copy link**, and a note to open it in a private window when watching on the same computer, because opening it in the parent's browser signs the dashboard out (on purpose, so a child can't reach parent controls).
- **The dashboard is redesigned:** separate panels for children or classes, videos, screens, fun facts, lessons and settings, a bar of buttons to jump between them, and every fold-out as a card row with an arrow. Settings are three rows with an icon and a short line: **Parent PIN** (was **Parent sign-in settings**), **Setup choices** and **FamilyTV on this computer**.
### Added
- **Firewall:** the .deb opens FamilyTV's ports (18080–18083 and 18443–18445) to private home and school networks only, in ufw when it's installed (even while it's off, so the rules work if it's turned on later) and in firewalld when it's running. Removing the package takes those rules away. The installer leaves a note in `/var/lib/familytv/firewall` only when the rules went in.
- A packaged FamilyTV only uses those ports, so the rules always match. A saved port outside them is replaced.
- When a firewall is on and the installer didn't open the ports (a ZIP copy, or a firewall turned on later), setup's screen pages and **Use FamilyTV on your phone** on the dashboard show the one command that lets local devices in, with **Copy command**.
- `scripts/deb-smoke.sh` checks the package's port and, where ufw is installed, that the six rules go in and come out again.

## [0.51.0] — 2026-12-16
### Added
- A .deb package for Ubuntu, elementary OS, Mint, Pop!_OS and Debian, for amd64 and arm64 (**FamilyTV-Linux-deb** in each CI run on main). It puts FamilyTV in `/usr/lib/familytv`, adds it to the app menu with its icon, and asks apt for the system's FFmpeg so setup usually doesn't download one. Opening it from the menu starts FamilyTV in the background for that user and sets it to start at log-in, as the double-click app does. Built by `scripts/build-deb.sh`.
- After an update through apt, opening FamilyTV stops the older copy that was still running and starts the new one.
- If the Linux ZIP app was opened first, the package takes over: its own menu entry and copy are tidied away, and the log-in entry points at the package.
- `sudo apt remove familytv` stops FamilyTV for every user and removes the log-in entries that point at the package. Families' profiles and settings stay in their home folders. On a package install, **Remove FamilyTV from this computer** on the dashboard says the program stays until the package is removed.
### Fixed
- On an Apple silicon Mac, the first video in the first scan could fail with "Could not read a video track and duration", because FFprobe's first run through Rosetta took longer than the 10 seconds FamilyTV allowed. FamilyTV now allows 30 seconds.

## [0.50.0] — 2026-12-16
### Changed
- Setup asks one question per screen. It opens on a welcome screen, then walks through the same eight steps in the same order, with **Step N of 8** and a bar at the top, big answer cards, **Continue** and **Back** on every screen, and a short slide between screens (off when the device asks for less motion). Enter moves on. **Skip this step** and **Finish later** stay at the bottom.
- The extras are now one question each: fun facts, learning games (only asked when fun facts are on), watching together at home or lessons in a classroom, and videos from YouTube links. The suggested answer is picked already.
- Finding videos is split into four screens: the FFmpeg offer (only when it's missing), where the videos are, which folder, and how many videos FamilyTV found.
- Adding a child is three screens (name, picture, how menus look), a class is two (name, grade), then **Add another?**.
- The parent PIN is typed twice. Linking a screen asks its name, whether it can start videos with the PIN, then shows the code and says when the screen is linked.
- Setup ends on **You're all set!** with a check and confetti, a list of what's done and how to open FamilyTV on a phone. If steps were skipped it says **Nice work. You're nearly there** instead.
- **Setup choices** on the dashboard now lists the current answers and has **Change setup choices**, which asks the same questions again, one per screen.
### Known limits
- Two new art spots wait for Joseph's art: `setup-welcome` and `setup-done` (see `docs/ART-NEEDED.md`).
- If you choose **Finish later** before answering the extras, everything stays on, as before, until you save **Setup choices**.

## [0.49.0] — 2026-12-16
### Added
- Setup is one flow of eight steps, one per screen, in this order: **Where will you use FamilyTV?**, **Create your parent account**, **Choose what FamilyTV does**, **Find your videos** (with the FFmpeg offer), **Add a child** or **Add a class**, **Choose what they can watch**, **Set a parent PIN** and **Link a TV or tablet**. The first question comes before the account exists, with **Back** to change it. Every step after the account can be skipped and finished later.
- A classroom has its own path. Setup adds a class (a name like Room 12 and a grade) instead of each child, the dashboard calls profiles **Classes**, and there is no per-child or watch-together type. At home the dashboard says **Children** and offers **Child** and, if it's on, **Watch together**.
- **Choose what FamilyTV does:** **Fun facts**, **Learning games**, **Watch together** (at home), **Lessons** (in a classroom) and **Add videos from YouTube**. Anything turned off is hidden in the dashboard, and the server keeps it off too: no ending facts, no games to send, no new watch-together groups, no lessons, no YouTube downloads. Games need fun facts. YouTube starts off. Videos, approvals, time limits and the parent PIN are always on.
- **Setup choices** on the dashboard changes where FamilyTV is used and what it does, at any time. Nothing made is deleted when something is turned off. It replaces **Where you use FamilyTV**.
- The computer app adds itself to the **Start** menu on Windows, **Launchpad** and the user's **Applications** folder on a Mac (a small app made on that Mac that only opens FamilyTV), and the app menu on Linux. Removing FamilyTV takes the entry away.
- The TV app (Android 0.40.0, version code 40) finds the computer again when its address changes. If the child's screen can't reach the computer, the TV looks on the Wi-Fi for the same computer by the certificate it already trusts, moves its link there and carries on, with no new code. If it can't find it in 15 seconds, it says to check the computer and the Wi-Fi, with **Try again** and **Pair again**.
### Changed
- When YouTube is on but yt-dlp is missing, the message says so in plain words and that YouTube can be turned off under **Setup choices**.
### Known limits
- A household that set up before 0.49.0 keeps everything on until it saves **Setup choices**.
- The Mac Launchpad entry and the Windows Start menu shortcut are checked only on GitHub's machines. The TV finding a moved computer runs only in the Android build there, and hasn't been tried on a real TV.

## [0.48.0] — 2026-12-16
### Added
- Setup now starts by asking **Where will you use FamilyTV?**, **At home** or **In a classroom**. At home, the dashboard hides the classroom tools: the **Classroom lessons** section, the **Classroom** profile type (and with it classroom subjects, team scoring and the classroom start screen) and the mention of Classroom Mode under **Fun facts**. **Where you use FamilyTV** on the dashboard changes the answer later, and nothing is deleted. A household that set up before 0.48.0 sees everything until it answers.
### Changed
- FFmpeg no longer downloads by itself. When it's missing, setup explains what FFmpeg is, which copy FamilyTV would download and who built it, its license (GNU GPL version 3, which needs no agreement to use) and where its source code is, and downloads only when the parent chooses **Download FFmpeg**. The manual steps are still there.
- Apple silicon Macs get the Intel Mac FFmpeg build, which runs through Rosetta. The Apple silicon files in the ffmpeg-static b6.1.1 release are built with `--enable-nonfree`, which FFmpeg marks "nonfree and unredistributable", so FamilyTV no longer fetches them. If Rosetta is missing, setup says how to add it.
- The scan result is in plain words ("Found 2 new videos. They wait for you to approve them."). The file that couldn't be read is behind a "Which video couldn't be read" link.
- FFmpeg notices are dark text on light yellow, and the messages are whole sentences.
- **Link a screen** says to type the code in the TV app, and on the computer app the one-time link uses the home Wi-Fi address instead of 127.0.0.1, so it works on another device.
### Fixed
- The 0.46.0 notes said FamilyTV downloads FFmpeg 6.1.1 everywhere. The release tag is b6.1.1, but the Linux files are FFmpeg 7.0.2 (John Van Sickle), Windows is 6.1.1 (gyan.dev) and the Intel Mac build is 6.1.1 (evermeet.cx).
- On Apple silicon, FamilyTV now runs both FFmpeg tools once right after the download, so Rosetta's first-run translation doesn't make the first scan fail. When FFprobe can't read a video, its own error goes in the log file.
### Known limits
- The Rosetta check runs only on a real Apple silicon Mac, which hasn't been tried.
- Home or classroom only changes what the dashboard shows. A Classroom profile made before switching to **At home** keeps working and keeps its type.

## [0.47.0] — 2026-12-16
### Added
- The TV app (Android 0.39.0) links to the computer app. It finds the computer on the Wi-Fi, and when the parent types the pairing code from **Link a screen** (or uses the phone QR flow), it proves it has that code over HTTPS, checks the computer's answer, and then trusts that computer's certificate by its fingerprint. The code itself is never sent. Playback, the child viewer and parent mode all use the pinned certificate. A server with a normal trusted certificate works as before.
- The computer app's Wi-Fi announcement also gives the plain address phones should open, so the TV's QR code sends the phone to a page it can load.
### Known limits
- If the computer's address changes, the TV asks for a new code.
- Opening parent mode on the TV for a computer needs the code typed once.
- Downloads started inside parent mode are turned off for a pinned computer.
- The Android build and tests run only on GitHub's machines. Not yet tried on a real TV with a real computer, including the Mac local-network prompt.

## [0.46.0] — 2026-12-16
### Added
- The computer app now runs in the background. Double-clicking it copies FamilyTV to the user's own programs folder, sets it to start when the computer does (the Run list on Windows, a launch agent on a Mac, the autostart folder on Linux), starts it with no window and opens the dashboard. Double-clicking a newer download stops the running copy and replaces it. No Docker, database, terminal or administrator permission is needed.
- The dashboard has **FamilyTV on this computer**: turn starting with the computer on or off, stop FamilyTV, or remove it. Removing it deletes the program and FFmpeg and, only if the parent ticks the box, the family's data. These buttons work only on the computer itself; a phone sees a note instead.
- If FFmpeg is missing, the computer app downloads FFmpeg 6.1.1 from the ffmpeg-static project's GitHub release and checks each file against a SHA-256 built into FamilyTV before using it. Setup shows that it's downloading, and a failed download shows **Try again** and the manual steps. A scan starts by itself once FFmpeg arrives.
- The computer app also serves HTTPS on a second port (8443 by default) with its own certificate, and announces itself on the Wi-Fi (mDNS, `_familytv._tcp`) with the certificate's fingerprint, ready for the TV app. `POST /api/pairing/check` lets a TV prove it has a pairing code over that connection and get back the computer's proof, so the TV can trust the certificate. The TV app doesn't use this yet.
- On Windows the app has no console window. Problems show in a message box, and the background app writes `familytv.log` in its settings folder.
### Changed
- The CI check of the computer app now covers the double-click install, the start-up entry, HTTPS, the FFmpeg download (no FFmpeg is preinstalled on the test machines), stopping, opening again and removing.
### Known limits
- Linux starts FamilyTV with the desktop login only; a server with nobody logged in should use the Docker install.
- There's no Start menu or Applications entry. To open FamilyTV after stopping it, double-click the downloaded file again.
- Not tried on a real Windows PC or Mac: the firewall and local-network prompts, the Mac background-item note, and restart behaviour.

## [0.45.1] — 2026-12-16
### Added
- In the computer app, the phone card shows a QR code. Parents point the phone's camera at it to open FamilyTV, with no address to type. It uses the small MIT-licensed `qrcode-generator` package and draws dark on white in every theme.
- The website and setup guide explain that FamilyTV is free with no catches, why Windows and macOS warn about it the first time (it isn't paid-signed), and how to get past each warning, step by step. READ-ME-FIRST.txt says the same.
### Changed
- The Mac steps follow current macOS, where Open Anyway in Privacy & Security replaces right-click Open.

## [0.45.0] — 2026-12-16
### Added
- A FamilyTV app for Windows, Mac and Linux computers, for families without a server. Double-click it and the browser opens setup by itself. It needs no Docker, database or terminal. It keeps its settings in the computer's usual app-settings folder and picks a free port, and running it again opens the browser on the copy already running. `scripts/build-desktop.sh` builds the zips, each with a READ-ME-FIRST.txt, and CI builds them and runs a start-to-scan check on Windows, Mac and Linux.
- In the computer app, setup asks "Where are your videos?" and lists the Videos, Movies, Downloads and Desktop folders and any plugged-in drives, so parents pick their videos folder in the browser and never type a path.
- In the computer app, the dashboard shows the address to type on a phone on the same Wi-Fi.
- If FFmpeg is missing, setup says so before a scan and shows the steps for that computer. FamilyTV also finds FFmpeg next to itself or in an `ffmpeg` folder beside it.
### Changed
- Reading and converting videos now works on Windows and Mac as well as Linux.
- In the computer app, only the computer running FamilyTV can create the parent account, so nobody else on the Wi-Fi can take over a fresh install.
- A fresh install no longer shows a failed scan before a videos folder is chosen; automatic scans wait for one, and Scan now stays hidden until then.
- The folder buttons are renamed "Back up a folder" and "Use this folder and find videos".
- The setup guide puts the computer app first and the Docker install second.
### Known limits
- The TV app can't link to the computer app yet, because release TV builds accept HTTPS addresses only. A browser on the TV works.
- The Windows and Mac apps aren't code-signed, so Windows SmartScreen and macOS Gatekeeper warn on first start. READ-ME-FIRST.txt shows how to open it anyway.

## [0.44.1] — 2026-12-16
### Fixed
- A browser test expected every Weather ending fact to credit the National Weather Service. Weather now also has library facts from Wikipedia, so the test accepts either source. It failed in CI about half the time.

## [0.44.0] — 2026-12-16
### Added
- 1,477 checked facts from the fun-fact library ship with FamilyTV, next to the 40 starter facts, across 20 subjects. 1,175 come from open data (countries, US states, the periodic table, NASA planet data and World Bank population figures), and 302 hand-written facts were each checked against a source page (mostly NASA and Wikipedia). Each one shows its source and links to it. Parents can hide them like starter facts. The library's facts still waiting on a check aren't included.
- `scripts/import-fact-library.py` rebuilds the shipped list from a newer `fun-facts.json`. Fact ids stay the same, so hidden facts and lesson steps keep working. `docs/FACT_SOURCES.md` lists the sources and their licenses.
### Changed
- When FamilyTV picks facts for a screen, it takes turns between subjects, so the hundreds of country and element facts can't crowd out the small subjects.

## [0.43.1] — 2026-12-16
### Added
- Fact pictures can use the Unsplash License. The form and guide say to skip Unsplash+ photos, which use a paid license, and to download each photo rather than link to it.

## [0.43.0] — 2026-12-16
### Added
- Fact pictures. **Add picture** on any fact takes a JPEG or PNG of up to 3 MB with what it shows, who made it, its license and an optional source link. The server checks the file is a real JPEG or PNG at least 64 pixels across, keeps it in the downloads folder and serves it to a child's screen only for a fact that profile can see. FamilyTV ships no pictures; the form asks for real, licensed pictures and no AI-made ones.
- Pictures show with their credit on the ending **Did you know?** screen and on classroom fact cards.
- **Picture Detective** (name what's in the picture) and **Memory Match** (match each picture with its name, untimed, remote-friendly). Both use only parent-added pictures and appear once facts have pictures of three different things. A parent sends them from the session controls like the other games.
### Changed
- **Easier games** also deals three pairs instead of four in Memory Match.
- `tools/shoot.mjs` sends games from the parent's session controls and also shoots the YouTube panel, the picture form and both picture games.

## [0.42.0] — 2026-12-16
### Added
- `./setup.sh`: one command to install. It checks Docker, lists the folders Plex, Jellyfin or Emby already share so you pick one by number, asks whether phones on your Wi-Fi should reach FamilyTV (and finds the server's network address), picks a free port, writes `.env` while keeping your other settings, adds the Snap settings when Docker is a Snap, starts FamilyTV, waits until it answers and prints the address to open on your phone. Running it again changes only what you change. `scripts/setup-test.sh` checks it in CI.
### Changed
- The setup guide starts with `./setup.sh`. Editing `.env`, looking up Plex paths and choosing a port moved to **Set it up by hand**.
### Removed
- The cartoon TV drawn in CSS on the online guide's home page. It's now a labeled **Art needed** placeholder (`guide-hero` in `docs/ART-NEEDED.md`).

## [0.41.0] — 2026-12-16
### Added
- **Add from YouTube** in the media library. A parent pastes a link to one video or a playlist (first 25 videos), and the server downloads it with yt-dlp, up to 1080p, with English captions when the video has them. Downloaded videos go to the approval queue like any other import, and removing one deletes its files. The panel says only to add videos you have the right to keep.
- The server image includes yt-dlp, and Compose keeps downloads in a writable `familytv_downloads` volume (or a host folder set with `FAMILYTV_DOWNLOAD_ROOT`). The media folder stays read-only.
### Security
- FamilyTV rebuilds each link from its video or playlist id before yt-dlp sees it, so only YouTube video and playlist links get through, and nothing else the parent pasted reaches yt-dlp. yt-dlp runs without a shell, with `--ignore-config`, a bare environment and a 3 hour limit.

## [0.40.0] — 2026-12-16
### Changed
- Games are sent by a parent, never picked by the child. The **Quiz** and **True or false** buttons are gone from the child's screen. A parent opens a child's **Session** on the dashboard and presses **Send Quiz** or **Send True or false**; the game opens on that child's screen within a couple of seconds (after the current video if one is playing). **Take back** cancels it. The end screen offers only **Back to videos**, and a finished game is cleared so it never comes back by itself. The server plays only the game a parent sent (`POST`/`DELETE /api/profiles/{id}/session/game`, `POST /api/watch/arcade/done`).
### Removed
- All AI-made pictures: the game host character from 0.39.0, the toy TV on the sign-in and dashboard headings, and the drawn moon on the ending screen. Each is now a labeled **Art needed** placeholder, listed in `docs/ART-NEEDED.md`.
- The ending-screen screenshot in the setup guide, which showed the drawn moon.

## [0.39.0] — 2026-12-15
### Changed
- Games are redone as a full-screen game show for the TV: Telly, an original FamilyTV host, reacts to each answer; answers are big lettered buttons in three colors with a thick focus ring for the remote; a row of five stars tracks the round; and each answer shows a **Did you know?** line with the fact and its source.
- The end screen celebrates: **Round complete!**, confetti, up to three stars, a title from **Warming Up!** to **Super Brain!**, and a fanfare when sounds are on. Reduced motion turns the animation off.
- **Quiz** and **True or false** on the child's screen are large colored tiles with Telly, not small tags.
- The starter questions have believable wrong answers (for example, the North Star and Sirius instead of the Moon), and false statements are plain sentences without "no" or "never".
- `tools/shoot.mjs` also renders each screen at TV size (1920×1080) and shows the game settings.

## [0.38.1] — 2026-12-15
### Changed
- `HANDOFF.md` links the 0.38.0 Android build.

## [0.38.0] — 2026-12-15
### Added
- Games (M7B): **Quiz** and **True or false** on the child's screen, off until a parent turns them on per profile. Rounds are five untimed questions with the right answer and source after each pick, a score at the end and no automatic next round. Games close when the session ends.
- Parent and teacher game settings: each game on or off, an easier two-answer quiz, sounds, read aloud, and two-team scoring for Classroom profiles.
- Prepared quiz questions and false versions for the 40 starter facts, optional game questions on facts you add or import, and `GET /api/watch/arcade/{format}`.
### Changed
- First-run setup is a guided flow, one step per screen: add a child, find videos, choose what they can watch, set a PIN and link a screen. The dashboard shows a short **Setup** card until it's done.
- The dashboard is quieter: one filled button per area, and the add-profile and link-screen forms fold away once you have some.

## [0.37.3] — 2026-12-15
### Changed
- `HANDOFF.md` lists the device checks for LukerPlus, the phone and the TV, with the current Android build.

## [0.37.2] — 2026-12-15
### Added
- "Using FamilyTV" guide on GitHub Pages: profiles, approvals, sessions, screens, fun facts, Classroom Mode, accessibility, backups and updates, and copy-and-paste AI prompts.
- `docs/VALIDATION.md`: what was checked automatically for M8 and what still needs a person.
### Changed
- The setup guide covers `.env` ports, the setup list, naming screens, choosing who is watching on a TV, parent mode inside the Android app and Snap Docker.
- `SECURITY.md` covers starting sessions at a screen, watch-together groups and Android parent mode.

## [0.37.1] — 2026-12-15
### Added
- `compose.snap.yaml` and `docs/SNAP_DOCKER.md` for Docker installed as a Snap on Ubuntu (issue #3). The default Compose file is unchanged and keeps `no-new-privileges`.

## [0.37.0] — 2026-12-15
### Added
- Watch together profiles: pick two to six children. By default they see only videos approved for every one of them; a parent can switch a group to videos approved for any of them. Groups use the children's own approvals and their own time limits and blocks.
- Any child, or a watch-together group, can be started on any linked screen: the screen asks who is watching and for the parent PIN.
- Parent mode in the Android app now opens the full dashboard inside the app, including file import and export, and signs out when you leave it.
- A getting-started list on the dashboard shows the five setup steps and hides itself when they're done. Creating the parent account now signs you straight in.
### Changed
- Linked screens show their name, not a number.
- Subject icons come from the subject's name with more subjects covered, never from a video's thumbnail.
- The Android first-run screen explains the two choices: a child's screen or a parent's device. Android is now 0.37.0 to match.

## [0.36.0] — 2026-12-15
### Added
- Fun-fact library in the parent dashboard: browse, search, hide, add, edit, import and export facts. Every fact needs a source. The 40 starter facts move to the server.
- Classroom profiles with a grade and subject list. A classroom screen shows only videos and facts for those subjects and grade.
- Classroom lessons: a teacher-paced list of approved videos and facts. Videos never start on their own.
- Fact cards: a classroom screen can step through up to 20 facts with Back and Next.
### Changed
- Ending facts now come from the library and respect the profile's grade and hidden facts. Any library subject can be an ending topic.

## [0.35.0] — 2026-12-15
### Added
- Set the dashboard's host address and port in `.env` (`FAMILYTV_BIND_ADDRESS`, `FAMILYTV_PORT`). See `.env.example`.
