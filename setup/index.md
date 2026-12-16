---
layout: guide
title: Set up FamilyTV
---

# Set up FamilyTV

Start on the computer that holds your videos. Get one sample clip approved and playing in a browser before you add a TV.

FamilyTV is a **development preview** for adult testers, not ready for children to use. Test with sample profiles and videos on a trusted home network. Don't expose a FamilyTV server to the public internet.

<nav class="jump" aria-label="Guide sections">
<a href="#on-a-windows-or-mac-computer">Windows or Mac</a>
<a href="#install-on-your-server">Linux server</a>
<a href="#approve-a-video">Approve a clip</a>
<a href="#connect-your-phone-and-tv">Pair a screen</a>
<a href="#test-a-session">Test a session</a>
<a href="#if-setup-gets-stuck">Troubleshoot</a>
</nav>

## On a Windows or Mac computer

The computer app runs FamilyTV in the background. It doesn't need Docker or a separate database. Keep the computer awake while someone watches.

1. Open [FamilyTV's CI builds](https://github.com/JPLuker/FamilyTV/actions/workflows/ci.yml). Choose a completed run with the **FamilyTV-computer-app** artifact. These ZIPs are development builds, not signed public releases. GitHub may ask you to sign in to download them.
2. Unzip the package for your computer: **windows-amd64** for 64-bit Intel or AMD Windows, **mac-arm64** for Apple silicon, or **mac-amd64** for Intel Macs. On Mac, **Apple menu → About This Mac** tells you which chip or processor you have. The ZIP set also includes Linux packages, but use Docker for a server without a desktop login.
3. Open **FamilyTV.exe** on Windows or **FamilyTV** on Mac. Open it on your own computer first. The downloaded launcher installs for your user, opens the browser and, in builds with background installation, sets FamilyTV to start when you sign in. If you're testing an older CI artifact, check its included **READ-ME-FIRST.txt**.
4. On that computer, choose **Create account**. The [six-step setup](#approve-a-video) follows. Once you have a parent account, you can use the QR code on the dashboard to open it from your phone on the same trusted Wi-Fi.

FamilyTV uses a free program called FFmpeg to read videos. If your computer doesn't have it, the setup page offers to download it. Read what it says, then choose **Download FFmpeg**. It takes a minute or two. [More about this download.](#about-the-ffmpeg-download)

### If Windows or your Mac warns you

Development downloads are not signed or notarized for distribution. Only proceed if you got the ZIP from the project's own GitHub Actions and you meant to run that build. Don't turn off your computer's security tools or make a system-wide exception.

- **Windows:** If SmartScreen gives you the option, open **More info** and check the file name before choosing **Run anyway** for that file. If FamilyTV asks for network access, allow it on **Private networks** only if you need other household screens to connect. Don't allow public network access.
- **Mac:** Try opening the file once. If Gatekeeper prevents it opening, go to **System Settings → Privacy & Security** and use **Open Anyway** for the FamilyTV file you just tried to open. If a Mac asks for local-network access, allow it only if you want to connect household devices. If your OS or administrator doesn't offer an exception, stop there.

### Stop or remove FamilyTV

On the host computer, open the dashboard section **FamilyTV on this computer**. Supported background builds let you turn off **Start FamilyTV when this computer starts**, stop the app or remove it. Removing it leaves your source videos alone. Leave the option to delete profile data unchecked if you plan to reinstall, and make a backup first. To open FamilyTV again after stopping it, open the downloaded launcher.

### About the FFmpeg download

FamilyTV doesn't include FFmpeg, so the download stays small. FFmpeg is made by the FFmpeg project, not by FamilyTV. When it's missing, the setup page offers one fixed copy from the [ffmpeg-static](https://github.com/eugeneware/ffmpeg-static/releases/tag/b6.1.1) project on GitHub, and nothing downloads until you choose **Download FFmpeg**. Before you choose, the page says:

- which copy it is: FFmpeg 7.0.2 built by John Van Sickle on Linux, FFmpeg 6.1.1 built by Gyan Doshi (gyan.dev) on Windows, and FFmpeg 6.1.1 built by Helmut K. C. Tessarek (evermeet.cx) on a Mac,
- that it's free software under the [GNU General Public License, version 3](https://www.gnu.org/licenses/gpl-3.0.html). You don't need to agree to anything to use it. The license lets anyone use, share and change FFmpeg, and anyone who shares it must also offer its source code,
- where its source code is (the FFmpeg project's own code for that version).

FamilyTV checks every file against a fingerprint built into FamilyTV before using it, and deletes a file that doesn't match. FFmpeg is kept beside FamilyTV, not mixed into it.

On a Mac with an Apple chip, FamilyTV uses the Intel Mac copy, which runs through Apple's Rosetta. The Apple-chip copy in that release is built with parts that FFmpeg marks as not allowed to be shared, so FamilyTV doesn't offer it. If your Mac doesn't have Rosetta yet, the page tells you how to add it.

If the download doesn't work, the setup page has a **Try the download again** button and the steps to install FFmpeg yourself.

## Install on your server

For this route you need Git, Docker Engine and the Compose plugin. Keep the first launch bound to the host until the parent account exists.

~~~sh
git clone https://github.com/JPLuker/FamilyTV.git
~~~

~~~sh
cd FamilyTV
~~~

~~~sh
./setup.sh --local
~~~

The setup script asks for a media folder and port, writes the answers to `.env` and starts the service. Use a directory on the host. FamilyTV reads the folder without modifying the source videos. Startup can take a few minutes on a first build.

<span id="share-a-plex-folder"></span>
<span id="start-familytv"></span>

If Plex, Jellyfin or Emby already runs through Docker, the picker can list their mounted folders. Select the host folder you want to share. For a server without a desktop, forward the local port with SSH. Replace the example port and SSH destination with yours, and leave the connection open while you visit `http://127.0.0.1:18081` on your computer:

~~~sh
ssh -L 18081:127.0.0.1:8080 user@server
~~~

<span id="if-another-app-uses-port-8080"></span>

If the port is in use, run setup again and choose a free port. You can also set one explicitly:

~~~sh
./setup.sh --local --port 18080
~~~

### Set it up by hand

Copy `.env.example` to `.env`, set `FAMILYTV_MEDIA_ROOT` to your host media directory and leave `FAMILYTV_BIND_ADDRESS=127.0.0.1` for first setup. Set `FAMILYTV_PORT` if you need a different port. From the repository root:

~~~sh
docker compose up -d --build
~~~

~~~sh
docker compose port api 8080
~~~

Use the printed host address and port, not the internal container port. The `/api/health` endpoint reports whether the API is up. The default local address is `http://127.0.0.1:8080`; use the address and port you actually chose. If you have a legacy `compose.override.yaml`, check it isn't replacing the intended bind or port.

### Choosing a folder later

In the parent dashboard, go to **Media library → Choose folder**. Choose a folder inside the collection you shared, then **Use this folder and scan**. On the computer app, the first-run folder picker uses **Use this folder and find videos**. On Docker, the host mount controls which files the app can reach.

## Approve a video

<figure>
<img src="../img/setup-account.webp" width="1280" height="720" loading="lazy" alt="The FamilyTV Create parent account screen with an empty password field">
<figcaption>Create the parent account on your FamilyTV server before adding a profile.</figcaption>
</figure>


Set up the first parent account on the host. Use a password of at least 12 characters. The guide then walks through:

1. **Where will you use FamilyTV?** Choose **At home** or **In a classroom**. At home, the classroom tools stay hidden. You can change this any time under **Where you use FamilyTV** on the dashboard.
2. **Add a child:** make a test profile and choose pictures, pictures and text, or text for the menus.
3. **Find your videos:** choose or scan the media folder. MP4, MKV and WebM are supported. A same-name WebVTT file such as `Forest.vtt` beside `Forest.mp4` supplies captions.
4. **Choose what they can watch:** select a sample and approve it for the test profile. Scanning does **not** approve videos.
5. **Set a parent PIN:** choose 6–12 digits if you want to allow a linked screen to start a one-video session with a parent's PIN.
6. **Link a TV or tablet:** generate a pairing code, or skip until you're ready.

<figure>
<img src="../img/setup-approval.webp" width="1280" height="720" loading="lazy" alt="FamilyTV’s setup review step with several demo videos selected for approval">
<figcaption>Only approve the videos you want this profile to see.</figcaption>
</figure>

**Skip** moves past a step. **Finish later** opens the dashboard. The **Setup → Continue setup** card takes you back to unfinished steps.

To review an individual video later, open **Media library**, choose **Preview**, then **Review**. Select **Approved for**, check any accessibility requirements and **Save review**. For reviewed batches, use **Approval queue and library coverage**.

## Connect your phone and TV

### Try a browser first

In the dashboard, choose **Screens → Link a screen → Get pairing code**. Open the **One-time viewer link** in a different browser profile or private window. Opening it in your parent browser signs that browser out. The linked screen waits for an active session.

### Add an Android phone, tablet or TV

The same test APK is for Android phones, tablets and Android TV (Android 8.0 or later). The [CI page](https://github.com/JPLuker/FamilyTV/actions/workflows/ci.yml) lists **FamilyTV-Android-debug** under builds that produced it; the [device checklist](https://github.com/JPLuker/FamilyTV/issues/1) tracks physical testing. Desktop 0.47.0 and Android 0.39.0 introduce computer-to-TV pairing, but the physical flow is not signed off. Don't treat an older APK as a test of the new flow.

1. Keep both devices on the same trusted home network. Open FamilyTV and choose **A child's screen**. For a parent phone or tablet, **A parent's device → Parent mode** opens the dashboard inside the app. Leaving Parent mode signs out.
2. Select the discovered host, or use **Advanced server address** if it isn't listed.
3. Create a six-character code with **Screens → Link a screen → Get pairing code** and enter it on the viewer. It expires after ten minutes. On a TV, **Pair using a phone** is an alternative. Scan the QR code, sign in on your phone, check that the identifier matches your TV, then choose **Pair TV** in **Screens** and **Open paired viewer** on the TV.
4. Once linked, choose the child's **Viewing profile** under that screen in the dashboard. Start viewing from **Session** on the corresponding profile. The screen stays paired after the session ends.

### Network notes

- **Computer app:** compatible TV builds can discover the computer on Wi-Fi and trust its local HTTPS certificate after pairing. If the computer's address changes, you may need to pair again. The phone QR opens the host's local address, so use trusted Wi-Fi.
- **Docker server:** follow the [household HTTPS guide](https://github.com/JPLuker/FamilyTV/blob/main/SECURITY.md#https-on-the-household-network). A normal TV build requires HTTPS with a certificate the device trusts. For a reverse proxy on the same host, keep the upstream bind local, preserve the Host header, set `FAMILYTV_SECURE_COOKIES=true` in `.env` and recreate the API with `docker compose up -d api`. A proxy in a separate container can't use the host's loopback address unless it uses host networking. Don't forward the service or database to the internet.
- A laptop or phone on a guest network may be isolated from the server. Test a correct address from the same trusted network first.

## Test a session

1. In **Child profiles**, open **Session** next to your test profile. Set **After one video** or **Finish by a clock time**, then start the session. A clip appears only if it is approved, fits the time left and meets the profile's settings.
2. On the linked screen, select the video or press **OK**. Check sound and captions. Use **Back** to return to choices. Videos don't autoplay.
3. Start it again, then choose **End now** from the parent's Session controls. The viewer should lock. For a timed test, start a fresh session, leave enough time for the clip to appear, then pause it before the cutoff. Check that the screen still locks at the deadline.

Next: [Use FamilyTV every day](../use/).

## If setup gets stuck

| What you see | What to check |
| --- | --- |
| The server won't start | Check `docker compose logs --tail=50 api db`. For a port collision, rerun setup with a free port. |
| Ubuntu shows an AppArmor error with Snap Docker | Use the [Snap Docker troubleshooting guide](https://github.com/JPLuker/FamilyTV/blob/main/docs/SNAP_DOCKER.md). The override was checked as configuration, not on a physical Snap host. |
| The scan finds no videos | Check the host mount, folder selected and file type; on Docker, `docker compose exec api ls -la /media` shows what the container can read. On a computer app, check whether FFmpeg finished installing. |
| A clip is in the library but not on the screen | Check **Approved for**, the assigned profile, accessibility settings and minutes remaining. |
| A phone or TV can't find the host | Check that it's awake and on the same trusted Wi-Fi. Try **Advanced server address**. For Docker HTTPS, check DNS, certificate trust and the proxy's upstream address. |
| A pairing code expires | Generate a new one under **Screens → Link a screen**. |
| The PIN stops working after several tries | Five wrong attempts pause PIN-starts on all screens for five minutes. |
| You need to move, update or recover the host | Back up before you change anything. See [Backups and updates](../use/#backups-and-updates). |

## Screenshots

These screenshots show the web app from FamilyTV 0.47.0 using a fictional profile. The viewer pictures are NASA photographs used in local demo clips: [Earth from Apollo 17](https://images.nasa.gov/details/as17-148-22727), [Earthset on the Far Side](https://images.nasa.gov/details/art002e021219), and [Earth From the Perspective of Artemis II](https://images.nasa.gov/details/art002e000192). NASA does not endorse FamilyTV.

Download the [desktop viewer PNG](../downloads/viewer-preview.png), [phone viewer PNG](../downloads/phone-preview.png), or [ZIP of both](../downloads/familytv-screenshots.zip).

### Android setup and playback

See [Add an Android phone, tablet or TV](#add-an-android-phone-tablet-or-tv) for setup steps and [Screens](../use/#screens) for Parent mode, PIN starts and unpairing.
