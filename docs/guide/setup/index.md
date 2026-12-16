---
layout: guide
title: FamilyTV setup guide
---

# Set up FamilyTV

FamilyTV runs on a computer at home that has your family's videos. You manage it from a browser on your phone or computer, and your child watches on a TV, tablet or browser. Your videos and profiles stay on that computer.

There are two ways to install it. Most families should use the computer app.

- **On a Windows or Mac computer:** download one file and double-click it. It keeps running in the background and starts again when the computer does. There's nothing else to install.
- **On a home server with Docker:** for people who already run Plex or Jellyfin on a Linux server.

<nav class="jump" aria-label="Guide sections">
<a href="#on-a-windows-or-mac-computer">Computer app</a>
<a href="#if-windows-or-your-mac-warns-you">Windows or Mac warning</a>
<a href="#stop-or-remove-familytv">Stop or remove</a>
<a href="#install-on-your-server">Server install</a>
<a href="#approve-a-video">Approve a video</a>
<a href="#connect-your-phone-and-tv">Pair your TV</a>
<a href="#test-a-session">Test a session</a>
<a href="#if-setup-gets-stuck">Troubleshooting</a>
</nav>

## On a Windows or Mac computer

1. Download the FamilyTV zip for your computer: **windows-amd64** for Windows, **mac-arm64** for a Mac from 2020 or later, **mac-amd64** for an older Mac. The test builds are on each [GitHub build](https://github.com/JPLuker/FamilyTV/actions/workflows/ci.yml) under **FamilyTV-computer-app**.
2. Open the zip.
3. Start FamilyTV:
   - **Windows:** double-click **FamilyTV.exe**. When Windows asks whether FamilyTV may use the network, choose **Allow**.
   - **Mac:** double-click **FamilyTV**. A Terminal window opens and says FamilyTV is running. You can close it.

   The first time, Windows or your Mac will probably warn you. [Here's why, and how to open it.](#if-windows-or-your-mac-warns-you)
4. Your browser opens FamilyTV's setup page by itself. FamilyTV has copied itself to your computer and now runs in the background, with no window to keep open. It starts again by itself when the computer restarts. A Mac shows a note saying a background item was added: that's FamilyTV.
5. Make a parent password. This only works on the computer running FamilyTV, so nobody else on your Wi-Fi can do it first.
6. Follow the steps. At **Find your videos**, choose where your videos are, like **Videos** or an external drive, then the folder inside it, and choose **Use this folder and find videos**.

FamilyTV uses a free program called FFmpeg to read videos. If your computer doesn't have it, FamilyTV downloads it by itself the first time, which takes a minute or two. [More about this download.](#about-the-ffmpeg-download)

**On your phone:** the dashboard shows a QR code and an address like `192.168.1.20:8080`. Point your phone's camera at the code while the phone is on the same Wi-Fi, and bookmark the page.

**Keep the computer on** while your family watches. Your settings are kept in `%AppData%\FamilyTV` on Windows and `~/Library/Application Support/FamilyTV` on a Mac.

### Stop or remove FamilyTV

Open the dashboard on the computer running FamilyTV and choose **FamilyTV on this computer** near the bottom. There you can:

- untick **Start FamilyTV when this computer starts**,
- choose **Stop FamilyTV**, until you open the downloaded file again or restart the computer,
- choose **Remove FamilyTV from this computer**. It stops, won't start again, and its program and FFmpeg are deleted. Your videos are never touched. Tick **Also delete profiles, viewing history and settings** to remove those too.

To open FamilyTV again later, double-click the file you downloaded. It finds the copy already on your computer and opens the dashboard.

### About the FFmpeg download

FamilyTV doesn't include FFmpeg, so the download stays small. When it's missing, FamilyTV downloads one fixed version (FFmpeg 6.1.1, from the [ffmpeg-static](https://github.com/eugeneware/ffmpeg-static/releases/tag/b6.1.1) project on GitHub) and checks every file against a fingerprint built into FamilyTV before using it. A file that doesn't match is deleted. That download is the only time FamilyTV goes to the internet by itself. FFmpeg is free software under the [GPL](https://github.com/eugeneware/ffmpeg-static/releases/download/b6.1.1/linux-x64.LICENSE), and it's kept beside FamilyTV, not mixed into it.

If the download doesn't work, the setup page has a **Try again** button and the steps to install FFmpeg yourself.

**To add a TV,** install the FamilyTV TV app on it while the computer is on and both are on the same Wi-Fi. The TV finds the computer by itself. In the dashboard, choose **Link a screen** to get a six-letter code, and type it on the TV (or scan the TV's QR code with your phone). The TV checks that code with the computer before it trusts it, so nobody else on the Wi-Fi can pretend to be your FamilyTV. If the computer's address changes later, the TV asks for a new code.

## If Windows or your Mac warns you

FamilyTV is free, with no catches. There are no ads, no subscription, no account with us and no tracking, and your videos and your family's information stay on your own computer.

Microsoft and Apple charge developers every year to "sign" their apps. FamilyTV isn't paid-signed, so the first time you open it, your computer says it doesn't know who made it. That's all the warning means. You only need to get past it once.

**On Windows**

1. Double-click **FamilyTV.exe**. A blue box says "Windows protected your PC".
2. Choose **More info**. A **Run anyway** button appears.
3. Choose **Run anyway**.
4. If Windows asks whether FamilyTV may use public and private networks, choose **Allow**. Your phone and TV need this to reach FamilyTV.

**On a Mac**

1. Double-click **FamilyTV**. Your Mac says FamilyTV can't be opened, or "Not Opened". Choose **Done** (or **OK**).
2. Open the Apple menu and choose **System Settings**, then **Privacy & Security** on the left.
3. Scroll down to **Security**. Next to the line about FamilyTV, choose **Open Anyway**, then enter your Mac's password.
4. Double-click **FamilyTV** again and choose **Open Anyway**.
5. If your Mac asks whether FamilyTV may accept incoming network connections, or find devices on your local network, choose **Allow**.

On an older Mac, you can instead right-click **FamilyTV**, choose **Open**, then choose **Open** again.

If you'd rather check FamilyTV first, all of its code is on [GitHub](https://github.com/JPLuker/FamilyTV), and each download is built there by GitHub, from that code.

## Install on your server

You'll need Git and Docker with the Compose plugin on the server. Run these commands there:

```sh
git clone https://github.com/JPLuker/FamilyTV.git
cd FamilyTV
./setup.sh
```

The setup script asks three things and suggests an answer for each, so you can press Enter through it:

1. **Your videos.** If Plex, Jellyfin or Emby runs in Docker on the server, the script lists the folders it already shares, and you pick one by number. Otherwise type the folder path. FamilyTV only reads this folder, and Plex keeps using the same files.
2. **Who can reach FamilyTV.** Say yes to open FamilyTV from phones on your Wi-Fi. Say no to keep it on the server only.
3. **The port.** The script picks a free one, so another app on port 8080 isn't a problem.

It saves your answers in `.env`, builds and starts FamilyTV (the first start takes a few minutes), waits until it answers, and prints the address to open on your phone. Open that address, create your parent account, and FamilyTV walks you through the rest.

Run `./setup.sh` again any time to change an answer. It keeps everything else in `.env`. On Ubuntu with Docker installed as a Snap, the script adds the Snap settings for you.

### Set it up by hand

If you'd rather not run the script, put these lines in `.env` beside `compose.yaml`, with your own folder, address and port:

```dotenv
FAMILYTV_MEDIA_ROOT="/mnt/media/TV"
FAMILYTV_BIND_ADDRESS="192.168.86.163"
FAMILYTV_PORT="8080"
```

Use the folder path on the server, not the path inside the Plex container. To see Plex's folders, run `docker inspect plex | jq -r '.[0].Mounts[] | "\(.Source) -> \(.Destination)"'`; the left side of each line is the server path. `FAMILYTV_BIND_ADDRESS=127.0.0.1` keeps FamilyTV on the server only. Then start it:

```sh
docker compose up -d --build
curl -fsS http://127.0.0.1:8080/api/health
```

The health response should include `"status":"ok"`. On Ubuntu with Docker installed as a Snap, see [Docker installed as a Snap](https://github.com/JPLuker/FamilyTV/blob/main/docs/SNAP_DOCKER.md).

### Choosing a folder later

After installation, open **Media library → Choose folder** in the parent dashboard to scan just one folder inside your videos folder. A WebVTT caption file with the same name, such as `Forest.vtt` beside `Forest.mp4`, is picked up as captions. You can also add videos from YouTube; see the user guide.

## Approve a video

Open the address the setup script printed. If you kept FamilyTV on the server only and the server has no desktop, run the following on your laptop instead. Replace `user@server` with your SSH login, keep the connection open, then visit `http://127.0.0.1:18081` on the laptop.

```sh
ssh -L 18081:127.0.0.1:8080 user@server
```

1. Create the parent account with a password of at least 12 characters. FamilyTV signs you in and walks you through five steps, one screen at a time: add a child, find your videos, choose what they can watch, set a 6 to 12 digit parent PIN (you need it to start videos on a TV), and link a TV or tablet. **Skip** moves past a step, and **Finish later** takes you to the dashboard. Until every step is done, the dashboard shows a **Setup** card with **Continue setup**.
2. Under **Media library**, choose **Scan now**. The server imports the whole mounted folder and its subfolders, skips duplicates and checks hourly for additions.
3. For a reviewed batch, open **Approval queue and library coverage**, choose the child, select matching videos and choose **Approve**. For an individual file, choose **Preview** to check it. Open **Review**, check the child under **Approved for**, then choose **Save review**. If the profile requires captions or described audio, verify those settings in the review too.

You can now test in a browser. Under **Screens**, open **Link a screen** and choose **Get pairing code**. Paste the one-time viewer link into a separate browser profile or private window on the same computer. Opening it in your parent browser signs that browser out. The paired screen waits until you start a viewing session.

## Connect your phone and TV

Complete parent setup first. The default address only works from the server. For a TV, use an HTTPS address on your home network that both the phone and TV can reach, with a certificate both devices trust.

If you already run an HTTPS reverse proxy on the server host, give FamilyTV its own hostname and point it at `127.0.0.1:8080`. Preserve the Host header. A proxy running in a separate container has its own loopback address, so that target only works for a proxy using the host network. Configure your household DNS and certificate for the hostname you choose. [Example Caddy configuration](https://github.com/JPLuker/FamilyTV/blob/main/SECURITY.md#https-on-the-household-network).

Add `FAMILYTV_SECURE_COOKIES=true` to the same `.env` file and run:

```sh
docker compose up -d api
```

Open your HTTPS address on your phone and sign in. Keep this development build on your household network.

For a LukerPlus debug test, connect to the same trusted Wi-Fi and enter `http://192.168.86.163:8095`. HTTP testing requires the server’s local HTTP cookie setting (Compose defaults to `FAMILYTV_SECURE_COOKIES=false`). Keep secure cookies enabled on production HTTPS deployments.

1. Install the APK from the Android device test issue. Download the ZIP, extract it and sideload the APK onto your Android device. On phones and tablets open FamilyTV from the app drawer and enter the server address and the six-character code from the parent dashboard. [APK and device checklist](https://github.com/JPLuker/FamilyTV/issues/1).
2. On the TV, enter your FamilyTV HTTPS address. Choose **Pair using a phone** and scan the QR code with your phone.
3. On the phone, open **Household devices**. Match the eight characters shown on the TV, then confirm the screen. Choose **Open paired viewer** on the TV.
4. To pair with the remote instead, choose **Household devices → Get pairing code** on your phone and enter the six-character code on the TV. The code expires after ten minutes. Once paired, give the screen a name such as "Den TV" and choose who it shows with its **Viewing profile** menu, then use **Session** to control viewing. The device stays linked across sessions. Choose **Disconnect all devices** to revoke the household’s device credentials.

## Test a session

The quick bar sits above the choices. Children get up to 12 eligible videos strung together in two rows. Swipe sideways or use the arrows to see the rest of the session’s choices. A new session can bring different videos onto the board. If you want a child’s next play to start where they stopped, enable **Resume a video from its saved position** in the parent profile settings. It starts off.

Videos appear under the subjects you entered in Review. On a video, open **•••** and choose **Save for later** to put it aside. It leaves this board and gets priority in the next session it fits. Finishing it clears the save.

Use the remote to choose the approved episode and press **OK** to play. Check the audio and captions. Use Back to return to the episode, then to the list. Start playback again and choose **End now** on your phone. The TV should return to the session ending.

For the cutoff test, start a fresh session and choose **Finish by a clock time**. Leave enough time for the whole clip or it won't appear in the list. Start the clip and pause before the deadline. Check that the TV locks when time runs out.

## If setup gets stuck

| What you see | What to check |
| --- | --- |
| The server won't start | Run `docker compose logs --tail=50 api db`. If the port is in use, run `./setup.sh --port 18080` with a free port. |
| The scan finds no files | Run `docker compose exec api ls -la /media`. If it's empty, run `./setup.sh` again and pick the right folder. FamilyTV accepts MP4, MKV and WebM. |
| You can preview an episode but the child can't see it | Check **Approved for**, the profile's accessibility requirements and how much session time is left. |
| The dashboard works on the server but the TV can't connect | Open the same HTTPS address on your phone over Wi-Fi. Check household DNS, the certificate and the proxy's upstream port. |
| The pairing code expired | Open **Household devices** and get a fresh code. |
| The API container won't start on Ubuntu with an AppArmor error | You're probably using Snap Docker. Follow [Docker installed as a Snap](https://github.com/JPLuker/FamilyTV/blob/main/docs/SNAP_DOCKER.md). |
| A TV says the PIN is wrong after several tries | Wait five minutes. Five wrong PINs pause starts on every screen. |

PostgreSQL stores your child profiles, approvals and session settings. Keep a separate backup of the video files. [Back up or restore the household database](https://github.com/JPLuker/FamilyTV/blob/main/docs/BACKUPS.md).

## Screenshots

These screens show a test profile with 12 approved sample clips. Download an individual PNG or save them all together.

<div class="shots">
<figure><img loading="lazy" src="../downloads/viewer-preview.png" alt="Two staggered rows with topic markers between groups of videos"><figcaption><a href="../downloads/viewer-preview.png" download="familytv-viewer.png">Child viewer PNG</a></figcaption></figure>
<figure><img loading="lazy" src="../downloads/phone-preview.png" alt="A phone showing the start of the two rows and the sideways navigation arrows"><figcaption><a href="../downloads/phone-preview.png" download="familytv-phone.png">Phone view PNG</a></figcaption></figure>
</div>

<a class="download" href="../downloads/familytv-screenshots.zip" download>Download all screenshots (ZIP)</a>

### Android setup and playback

The app searches for FamilyTV at setup. The debug build checks the configured LukerPlus address automatically. Other installations can advertise their HTTPS origin using DNS-SD: on the LAN host with Avahi running, copy `deploy/familytv.service` to `/etc/avahi/services/` after editing the port and origin to match the address trusted by your devices. Manual entry is under **Advanced server address**.

The first screen offers two choices. **A child's screen** pairs the device with a code from the dashboard. **A parent's device** opens **Parent mode**: the full dashboard inside the app, including importing and exporting files. Leaving parent mode signs you out.

Set the parent PIN under **Parent sign-in settings**. Before generating a device code or authorizing a TV, you can allow that screen to start a one-video session. When the session ends, the screen asks **Who is watching** and for the parent PIN. You can pick any child or watch-together group, and the screen then shows that choice. Each start respects the chosen profile's viewing windows and allowances. Five wrong PINs pause starts on every screen for five minutes.

Tap a tile or press OK to play. The tile’s menu holds Save for later. The player returns to choices when the video finishes. During import and scan, FamilyTV fills category and subject from available local sidecar categories, genres and recognized topic metadata. Review still controls approval.
