---
layout: guide
title: Set up Montessori
---

# Set up Montessori

Start on the computer that has your videos. Once Montessori is open there, you can connect another screen to watch.

> **Early test version.** Try it yourself with sample videos before letting children use it. Keep it on your home Wi-Fi. Don’t make it available over the internet.

## Choose your device

<div id="on-a-windows-or-mac-computer"></div>
<div class="paths method-picker">
<a href="#setup-windows" data-method="setup-windows"><strong>Windows</strong><small>Set up the PC that has your videos.</small></a>
<a href="#setup-mac" data-method="setup-mac"><strong>Mac</strong><small>Set up the Mac that has your videos.</small></a>
<a href="#setup-linux" data-method="setup-linux"><strong>Linux desktop</strong><small>Ubuntu, elementary OS, Mint, Pop!_OS or Debian.</small></a>
<a href="#connect-your-phone-and-tv" data-method="connect-your-phone-and-tv"><strong>Android phones, tablets and TVs</strong><small>Connect another screen after setting up your computer.</small></a>
<a href="#setup-browser" data-method="setup-browser"><strong>Web browser</strong><small>Watch without installing another app.</small></a>
<a href="#install-on-your-server" data-method="install-on-your-server"><strong>Linux server</strong><small>Advanced setup for people who already use Docker.</small></a>
</div>

<nav class="jump" aria-label="More setup help">
<a href="#approve-a-video">Add your first video</a>
<a href="#test-a-session">Try watching</a>
<a href="#if-setup-gets-stuck">Get help</a>
</nav>

<section class="method-guide" id="setup-windows" aria-labelledby="setup-windows-title">
<h2 id="setup-windows-title">Set up on Windows</h2>
<p><a class="download" href="https://github.com/JPLuker/Montessori/actions/runs/49867200592/artifacts/17032066877" data-package="Montessori-Windows" data-platform="Windows">Download for Windows</a></p>
<p class="download-note">For 64-bit Intel and AMD PCs. Sign in to GitHub to download.</p>
<ol>
<li>Open <strong>Downloads</strong>. Right-click the ZIP you saved and choose <strong>Extract All</strong>. If it contains another ZIP, extract the one ending in <strong>windows-amd64.zip</strong>.</li>
<li>From the extracted folder, open <strong>Montessori.exe</strong>. Montessori opens in your browser. If Windows asks about network access, allow <strong>Private networks</strong> only if you want to connect other screens at home.</li>
<li>Follow the <a href="#approve-a-video">setup steps</a> on screen. Keep this PC awake while someone watches. To open Montessori again later, find it in the <strong>Start</strong> menu.</li>
</ol>
<p><a href="#if-windows-or-your-mac-warns-you">Windows won’t open the app?</a></p>
</section>

<section class="method-guide" id="setup-mac" aria-labelledby="setup-mac-title">
<h2 id="setup-mac-title">Set up on Mac</h2>
<p>Open the <strong>Apple menu → About This Mac</strong>. If it says <strong>Chip</strong> with a name like M1 or M4, pick Apple chip. If it says <strong>Processor</strong> with an Intel name, pick Intel.</p>
<div class="download-row"><a class="download" href="https://github.com/JPLuker/Montessori/actions/runs/49867200592/artifacts/17032066877" data-package="Montessori-Mac-Apple" data-platform="Apple chip">Download for Mac (Apple chip)</a><a class="download" href="https://github.com/JPLuker/Montessori/actions/runs/49867200592/artifacts/17032066877" data-package="Montessori-Mac-Intel" data-platform="Intel Mac">Download for Mac (Intel)</a></div>
<p class="download-note">Sign in to GitHub to download.</p>
<ol>
<li>Open <strong>Downloads</strong> and double-click the ZIP you saved. If it contains another ZIP, open the one ending in <strong>mac-arm64.zip</strong> for an Apple chip or <strong>mac-amd64.zip</strong> for Intel.</li>
<li>From the extracted folder, open <strong>Montessori</strong>. Montessori opens in your browser. If your Mac asks for local network access, allow it only if you want to connect other screens at home.</li>
<li>Follow the <a href="#approve-a-video">setup steps</a> on screen. Keep this Mac awake while someone watches. To open Montessori again later, find it in <strong>Launchpad</strong> or your <strong>Applications</strong> folder.</li>
</ol>
<p><a href="#if-windows-or-your-mac-warns-you">Mac won’t open the app?</a></p>
</section>

<section class="method-guide" id="setup-linux" aria-labelledby="setup-linux-title">
<h2 id="setup-linux-title">Set up on a Linux desktop</h2>
<p><a class="download" href="https://github.com/JPLuker/Montessori/actions" data-package="Montessori-Linux-deb" data-platform="Linux">Download for Linux (.deb)</a></p>
<p class="download-note">For Ubuntu, elementary OS, Mint, Pop!_OS and Debian. Sign in to GitHub to download. The ZIP holds two files: <strong>amd64</strong> for most PCs and <strong>arm64</strong> for ARM computers.</p>
<ol>
<li>Unzip the download. Open a terminal in that folder and run <code>sudo apt install ./montessori_*_amd64.deb</code> (or the arm64 file on an ARM computer). Your software center can also open the file.</li>
<li>Open <strong>Montessori</strong> from your app menu. It starts in the background and opens setup in your browser. It starts again by itself when you log in.</li>
<li>Follow the <a href="#approve-a-video">setup steps</a> on screen. Keep this computer awake while someone watches.</li>
</ol>
<p>The package also asks for FFmpeg from your system, so setup usually won’t need to download it. To remove Montessori, run <code>sudo apt remove montessori</code>. Your videos, profiles and settings stay in your home folder.</p>
</section>

### If Windows or your Mac warns you

These are test downloads that haven’t been signed for Windows or Mac. Only open one if it came from the official Montessori GitHub page and you meant to install it. Don’t turn off your computer’s security settings. If you’re unsure or this is a work or school computer, stop and ask for help.

### Stop or remove Montessori

On your computer, open the parent controls and find **Montessori on this computer**. There you can stop it, turn off automatic startup, or remove it. Removing it leaves your videos alone. Back up first and leave the option to delete profile data unchecked if you plan to use it again.

### About the FFmpeg download

Montessori may offer to download a free tool called FFmpeg so it can read your videos. Choose **Download FFmpeg** if you want Montessori to get it for you. On a Mac with an Apple chip, you may be asked to install Rosetta first. If the download fails, choose **Try the download again**. [Read more about what Montessori downloads.](https://github.com/JPLuker/Montessori/blob/main/SECURITY.md)

<section class="method-guide" id="install-on-your-server" markdown="1" aria-labelledby="install-on-your-server-title">
<h2 id="install-on-your-server-title">Set up a Linux server</h2>

<p><a class="download" href="https://github.com/JPLuker/Montessori">Get the server files on GitHub</a></p>

For this route you need Git, Docker Engine and the Compose plugin. Keep the first launch bound to the host until the parent account exists.

~~~sh
git clone https://github.com/JPLuker/Montessori.git
~~~

~~~sh
cd Montessori
~~~

~~~sh
./setup.sh --local
~~~

The setup script asks for a media folder and port, writes the answers to `.env` and starts the service. Use a directory on the host. Montessori reads the folder without modifying the source videos. Startup can take a few minutes on a first build.

<span id="share-a-plex-folder"></span>
<span id="start-montessori"></span>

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

Copy `.env.example` to `.env`, set `MONTESSORI_MEDIA_ROOT` to your host media directory and leave `MONTESSORI_BIND_ADDRESS=127.0.0.1` for first setup. Set `MONTESSORI_PORT` if you need a different port. From the repository root:

~~~sh
docker compose up -d --build
~~~

~~~sh
docker compose port api 8080
~~~

Use the printed host address and port, not the internal container port. The `/api/health` endpoint reports whether the API is up. The default local address is `http://127.0.0.1:8080`; use the address and port you actually chose. If you have a legacy `compose.override.yaml`, check it isn't replacing the intended bind or port.

### Choosing a folder later

In the parent dashboard, go to **Videos** and choose **Change folder**. On the computer app, places on this computer are on the left and folders on the right; each folder shows how many videos it holds. Open folders until you find yours, then choose **Use this folder**. Nothing changes until you do. On Docker, the picker shows the collection you shared, and the host mount controls which files the app can reach.

</section>

<h2 id="approve-a-video">Add your first video</h2>

<figure>
<img src="../img/setup-account.webp" width="1280" height="720" loading="lazy" alt="The Montessori welcome screen, with a placeholder for welcome art and a Let’s start button">
<figcaption>Setup asks one question per screen. You can change every answer later.</figcaption>
</figure>

On the computer running Montessori, setup starts with a welcome screen, then asks one question per screen. A bar at the top shows which of the eight steps you're on:

1. **Where:** choose **At home** or **In a classroom**. At home you add each child. In a classroom you add a class instead, so students don't need their own profiles.
2. **Your account:** choose a parent password with at least 12 characters, then **Create account**. Only grown-ups sign in.
3. **Extras:** answer one question each about **fun facts**, **learning games** (only asked if fun facts are on), **watching together** (at home) or **lessons** (in a classroom), and **videos from YouTube links**. The suggested answer is already picked. Videos, approvals, time limits and the parent PIN are always on.
4. **Videos:** if Montessori asks for a free tool called FFmpeg, read what it is and choose **Download FFmpeg** or **Not now**. Then pick where your videos are, open folders until you see the right one, and choose **Use this folder**. Montessori tells you how many videos it found. Only using YouTube? Choose **I’ll only use YouTube** and paste your links on the next page, one per line.
5. **Children** or **Classes:** type a child's name, pick their picture, choose how menus look, then **Add** them. For a class, type its name, like Room 12, pick its grade, then **Add** it. Then say whether to add another.
6. **What they watch:** tick the videos each child or class may watch, then **Approve**. Scanning does **not** approve videos.
7. **Parent PIN:** type 6–12 digits, then type them again to check. You use it on a screen to start a video.
8. **TV** or **Classroom screen:** choose **In a web browser** (easiest) or the TV app, and say whether a grown-up can start watching right on that screen with your PIN (or your parent password if you have no PIN). Open the link, or type the code on the TV. Setup tells you when it's linked. You can rename a screen later under **Screens**.

When you finish, setup shows what's done and how to open Montessori on your phone.

<figure>
<img src="../img/setup-approval.webp" width="1280" height="720" loading="lazy" alt="The Montessori setup question What can Robin watch?, with two videos ticked and an Approve 2 for Robin button">
<figcaption>Only approve the videos you want each child to see.</figcaption>
</figure>

**Back** returns to the question before. **Skip this step** moves on to the next step. **Finish later** opens the dashboard, and the **Setup → Continue setup** card takes you back to unfinished steps. To change where you use Montessori or its extras, open **Setup choices** on the dashboard and choose **Change setup choices**. It asks the same questions again, one per screen. Nothing you made is deleted when you turn something off.

To review an individual video later, open **Media library**, choose **Preview**, then **Review**. Select **Approved for**, check any accessibility requirements and **Save review**. For reviewed batches, use **Approval queue and library coverage**.

<section class="method-guide" id="setup-browser" aria-labelledby="setup-browser-title">
<h2 id="setup-browser-title">Watch in a web browser</h2>
<p>No extra download. Keep the computer running Montessori awake, and use a device on the same home Wi-Fi.</p>
<ol>
<li>In the parent controls, open <strong>Screens → Link a screen → Get pairing code</strong>.</li>
<li>Open the <strong>One-time viewer link</strong> on the device you’ll watch on. If you’re trying this on the same computer, use a private browser window so you stay signed in as a parent in your regular window.</li>
<li>Go back to the parent controls and <a href="#test-a-session">start watching</a>.</li>
</ol>
</section>

<section class="method-guide" id="connect-your-phone-and-tv" aria-labelledby="connect-your-phone-and-tv-title">
<h2 id="connect-your-phone-and-tv-title">Connect an Android phone, tablet or TV</h2>
<p>Use the same test app for Android phones, tablets and Android TV (Android 8 or later). On an iPhone or iPad, <a href="#setup-browser">use a web browser</a> instead.</p>
<p><a class="download" href="https://github.com/JPLuker/Montessori/actions/runs/49867200592/artifacts/17031184236" data-package="Montessori-Android-debug" data-platform="Android">Download for Android / Android TV</a></p>
<p class="download-note">Sign in to GitHub to download. Unzip the file and open <strong>app-debug.apk</strong> on your Android device to install. It isn’t in an app store. If Android asks you to allow installs from that app, only proceed if you trust where you got the download. Physical TV setup is still being tested.</p>
<ol>
<li>Put your computer and the new screen on the same home Wi-Fi. Open Montessori on the new screen and choose <strong>A child’s screen</strong>.</li>
<li>Pick your computer from the list. On that computer, open <strong>Screens → Link a screen → Get pairing code</strong>.</li>
<li>Enter the six-character code on the new screen. It’s good for ten minutes. On a TV you can also choose <strong>Pair using a phone</strong> and follow the prompts after scanning the QR code.</li>
<li>Under <strong>Screens</strong> on your computer, pick the child’s <strong>Viewing profile</strong>. Then <a href="#test-a-session">start watching</a>. The screen stays connected for next time.</li>
</ol>
<p>Want the parent controls on an Android phone or tablet? Choose <strong>A parent’s device → Parent mode</strong>.</p>
</section>

<span id="add-an-android-phone-tablet-or-tv"></span>
<span id="try-a-browser-first"></span>

<details class="extra-detail" markdown="1">
<summary>Advanced network help</summary>


- **Computer app:** compatible TV builds can discover the computer on Wi-Fi and trust its local HTTPS certificate after pairing. If the computer's address changes, you may need to pair again. The phone QR opens the host's local address, so use trusted Wi-Fi.
- **Docker server:** follow the [household HTTPS guide](https://github.com/JPLuker/Montessori/blob/main/SECURITY.md#https-on-the-household-network). A normal TV build requires HTTPS with a certificate the device trusts. For a reverse proxy on the same host, keep the upstream bind local, preserve the Host header, set `MONTESSORI_SECURE_COOKIES=true` in `.env` and recreate the API with `docker compose up -d api`. A proxy in a separate container can't use the host's loopback address unless it uses host networking. Don't forward the service or database to the internet.
- A laptop or phone on a guest network may be isolated from the server. Test a correct address from the same trusted network first.

</details>

## Test a session

1. On your computer, open **Child profiles** and choose **Session** beside the child’s name.
2. Pick **After one video** or **Finish by a clock time**, then start. On the connected screen, tap a video or select it with the remote.
3. To stop watching, choose **End now** from the parent controls. The connected screen should lock.

Next: [Use Montessori every day](../use/).

## If setup gets stuck

- **I can’t find any videos.** Check you picked the right folder. If Montessori asks to download FFmpeg, let that finish and try again. Start with a short MP4 you know plays on your computer.
- **A video isn’t showing up on the TV.** In the video’s **Review**, check **Approved for**. Make sure the TV is using that child’s profile and there’s enough time left to finish the video.
- **My phone or TV can’t find the computer.** Keep the computer on and awake. Put both devices on your home Wi-Fi, not the guest Wi-Fi. If it’s still missing, open **Advanced network help** above.
- **A phone or TV just keeps loading.** A firewall on the computer may be blocking it. The Linux .deb opens Montessori's ports to your home network by itself. If you used the ZIP, or turned a firewall on later, setup and the dashboard show the one command to run, with **Copy command**.
- **I want to watch in a browser, not the TV app.** In setup, choose **In a web browser** at **How will your family watch?**, then open the link on the child's screen. To watch on the same computer, open it in a private window, because opening it in your own browser signs the dashboard out.
- **My code expired.** Get a new one from **Screens → Link a screen**.
- **My PIN stopped working.** After five wrong guesses, wait five minutes before trying again.
- **I need to move or update Montessori.** [Make a backup first](../use/#backups-and-updates).

## Screenshots

These screenshots show the web app from Montessori 0.47.0 using a fictional profile. The viewer pictures are NASA photographs used in local demo clips: [Earth from Apollo 17](https://images.nasa.gov/details/as17-148-22727), [Earthset on the Far Side](https://images.nasa.gov/details/art002e021219), and [Earth From the Perspective of Artemis II](https://images.nasa.gov/details/art002e000192). NASA does not endorse Montessori.

Download the [desktop viewer PNG](../downloads/viewer-preview.png), [phone viewer PNG](../downloads/phone-preview.png), or [ZIP of both](../downloads/montessori-screenshots.zip).

### Android setup and playback

See [Add an Android phone, tablet or TV](#connect-your-phone-and-tv) for setup steps and [Screens](../use/#screens) for Parent mode, PIN starts and unpairing.
