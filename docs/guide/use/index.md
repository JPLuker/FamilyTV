---
layout: guide
title: Using Montessori
---

# How to use Montessori

Choose what they can watch and when watching ends. To connect a screen, see [Setup](../setup/).

Montessori is in development. These steps describe the current build. Test with a sample library and test profiles on your home network; see [what's been checked](https://github.com/JPLuker/Montessori/blob/main/docs/VALIDATION.md) for what still needs testing.

<nav class="jump" aria-label="Guide sections">
<a href="#profiles">Profiles</a>
<a href="#approve-videos">Approve videos</a>
<a href="#add-videos-from-youtube">YouTube imports</a>
<a href="#sessions">Sessions</a>
<a href="#screens">Screens</a>
<a href="#fun-facts">Fun facts</a>
<a href="#classroom-mode">Classroom Mode</a>
<a href="#games">Games</a>
<a href="#accessibility">Accessibility</a>
<a href="#backups-and-updates">Backups and updates</a>
<a href="#use-ai-try-this">Use AI? Try this</a>
</nav>

## Profiles

Open **Children** (at home) or **Classes** (in a classroom) in the dashboard. A profile saves what a child or class can watch and how menus look. There are three types. At home you see **Child** and, if it's on, **Watch together**. In a classroom every profile is a class.

- **Child:** one child. Videos appear only after you approve them for this child.
- **Watch together:** two to six children watching at once. A group has no approvals of its own. Under **Videos to show**, **Only videos approved for every child here** is the default and suits siblings of different ages. **Videos approved for any child here** shows everything any of them may watch. The group's own blocks, video length limit and time limits apply on top. To delete a child who belongs to a group, take them out of the group first.
- **Class:** a teacher-led screen with a grade and a list of subjects. See [Classroom Mode](#classroom-mode).

Each profile also has:

- **Navigation:** pictures, pictures and text, or text.
- **Maximum video length:** longer videos stay hidden.
- **Content restrictions:** series, creators or categories that stay blocked even if you approved a video from them.
- **Viewing windows and daily allowances:** when viewing can happen and how many minutes a day, overall or per category.
- **Ending fact topic:** the subject of the fact shown when a session ends.
- **Discovery preferences:** how many choices appear, favorite subjects, reading detail and how suggestions are spread out.

Choose **Export profile settings** to save a copy of your profiles.

## Approve videos

Imported videos stay unapproved until you choose who can watch them. Approval doesn't override profile restrictions or a session deadline.

1. Under **Media library**, choose **Scan now**. Montessori imports new videos from your media folder and its subfolders, skips duplicates and checks again every hour. It accepts MP4, MKV and WebM. A WebVTT caption file with the same name, such as `Forest.vtt` beside `Forest.mp4`, is picked up as captions.
2. When videos are waiting, a card at the top of **Videos** lists them. Pick who can watch and choose **Approve all**, or **Approve** one at a time. The list below has **All**, **Waiting** and **Approved** filters.
3. For one video, choose **Review**. Tick each child under **Who can watch this?**, check the **Subject** (Montessori guesses it from the title), and choose **Save and approve**. With nobody ticked the button says **Save without approving**. If a profile needs captions or audio description, mark them as verified here.
4. For many videos, open **Approval queue and library coverage**, choose a child, select videos and choose **Approve**. **Revoke** takes approval away again. The coverage panel shows how many approved videos the child can actually play, and why the rest are hidden.

You approve videos for children, not for watch-together groups. A group uses its members' approvals.

The subject you enter in Review decides where a video sits on the child's board and which icon it gets. Icons come from the subject's name, never from the video's picture.

## Add videos from YouTube

**Add from YouTube** shows when you answered yes to **Add videos from YouTube links?** in setup. To change it, open **Setup choices** on the dashboard and choose **Change setup choices**. Under **Media library → Add from YouTube**, paste a link to a video or a playlist, or a whole list of links, one per line (up to 50). Tick who can watch them and choose **Add**. Lines that aren't YouTube links are listed as skipped. Montessori downloads it on your server, up to 1080p, with English captions when the uploader added them. A playlist adds its first 25 videos. The list under the box shows each video's title, a progress bar and whether it was added. Videos are approved for the children you ticked as soon as they download. With nobody ticked, they wait for you to approve them. Removing a downloaded video also deletes its file.

Only add videos you have the right to keep. YouTube's terms allow downloads only through its own download button or with the owner's permission, so this fits your own videos, videos with a Creative Commons license, and videos the owner said you can save. Copyright still applies to anything you download.

<details class="extra-detail" markdown="1">
<summary>Advanced YouTube download help</summary>

Downloads use yt-dlp, included in the Montessori Docker image. A standalone host needs yt-dlp installed. Downloads can fail when YouTube changes its service; rebuilding the server can pick up a newer yt-dlp, but won't necessarily fix the problem. Private, members-only and live videos aren't supported.

</details>

## Sessions

<figure>
<img src="../img/parent-dashboard.webp" width="1280" height="720" loading="lazy" alt="Montessori parent dashboard with viewing session settings visible for the demo profile">
</figure>


A child’s screen waits until you start watching time, called a **session** in Montessori. Start one from **Session** on a child's profile and choose when it ends:

- **When I stop it**
- **After one video**
- **After a duration**
- **Finish by a clock time.** Only videos that fit the time left appear.

The viewer starts a video only when someone selects it. When it finishes, the viewer returns to choices unless the ending rule stops the session. To stop playback from the dashboard, use **End now** or **End after current video** in the active session.

When the session ends, the screen shows a short fun fact, or a message if you selected **Quiet ending**. You can add ending music by putting `session-ending.ogg` in your media folder and turning on **Session-ending music** in the profile. Screen time continues while a video is paused or while the child browses. Changing screens doesn't restart the clock.

## Screens

Under **Screens → Link a screen**, enter a name such as “Den TV” and choose **Get pairing code**. Enter the six-character code within ten minutes on a browser that offers code entry, or open the one-time viewer link. See [web app setup](../setup/#setup-browser).

Each screen shows one profile at a time; pick it with **Viewing profile**. If you allow starts on a screen, it shows **Ready when you are** while no session is running. Pick who's watching (any child or watch-together group), choose one video, 30 minutes or an hour, type your parent PIN (or parent password when no PIN is set) and choose **Start watching**. Right after a session ends, the screen keeps showing the ending for an hour instead of offering a new start.

The child's player only pauses. There's no skipping, rewinding or speed change.

To keep the child's screen as an app on a phone or tablet, open **Keep Montessori on this screen** on it and follow the steps. On your home network's plain address, browsers add it as a home-screen shortcut; a full install needs an HTTPS address the device trusts. Five wrong PINs pause starts on every screen for five minutes.

**Disconnect all devices** signs out every paired screen at once.

## Fun facts

Open **Fun facts** in the dashboard. Montessori comes with about 1,500 facts across 21 subjects: 40 starter facts and the checked part of the Montessori fun-fact library. You can hide any of them, but only edit or delete facts you added. Every fact needs a subject, a grade range and a source. When a child has no ending topic, Montessori takes turns between subjects so one big subject doesn't fill every ending.

- **Browse, add and import facts:** filter by subject, search, hide a fact you don't want, or add your own.
- Hidden facts never appear on a child's screen.
- **Import or export facts** takes a JSON file of up to 8 MB. It can be a list of facts, or an object with a `facts` list. Each fact needs `text` (up to 280 characters), `subject` (up to 40 characters, no commas; `topic` also works) and `source` (up to 120 characters). `grade_min` and `grade_max` are 0 to 12, where 0 is kindergarten; leave them out for all grades. `url` or `source_url` is optional. `quiz` is optional too; see [Games](#games). Other fields are ignored. Facts you already have are skipped, and the import tells you which rows had problems.
- **Game questions (optional)** on a fact you add: a quiz question with its right answer and up to three wrong answers, and a false version of the fact for True or false. Check each answer against the fact's source.
- **Export the facts you added** saves your own facts in the same format, so you can edit them and import them again.
- **Add picture** on any fact adds a real photo or drawing: a JPEG or PNG of up to 3 MB, what it shows (like **Saturn**), who took or made it, and its license (your own picture, public domain, CC0, CC BY, CC BY-SA, the Unsplash License or used with permission), with an optional link to where it came from. Use only pictures you're allowed to use, like your own, public domain pictures from NASA or the Library of Congress, or free photos from Unsplash, and no AI-made pictures. On Unsplash, skip photos marked Unsplash+, which use a paid license, and download each photo rather than linking to it. Montessori comes with no pictures. A fact's picture shows on the ending **Did you know?** screen and on classroom fact cards, always with its credit. **Change picture** replaces it or edits its details, and **Remove picture** deletes the file. **Only facts with pictures** narrows the list.

```json
[
  {"text": "Owls can turn their heads about 270 degrees.", "subject": "Animals", "grade_min": 1, "grade_max": 6, "source": "Your source", "url": "https://example.org/owls"}
]
```

## Classroom Mode

Classroom Mode shows only if you chose **In a classroom** in setup. If you chose **At home**, open **Setup choices** on the dashboard, choose **Change setup choices**, then **In a classroom**. **Classroom lessons** shows when you answer yes to planning lessons there too. Nothing is deleted when you switch back.

Add a class under **Classes**. Choose a grade and, if you like, a list of subjects, one per line. The classroom screen then shows only approved videos and facts in those subjects and that grade.

Under **Classroom lessons**, build a lesson: give it a title, add approved videos and facts, and put them in order. On the classroom screen, open the lesson. You move through it with **Back** and **Next**; videos play only when you choose **Play video**. **Fact cards** steps through up to 20 facts for the class.

## Games

Games are off until you turn them on. They need fun facts and learning games turned on under **Setup choices → Change setup choices**. Then open a profile with **Edit**, open **Games** and tick **Show games**. Then choose:

- **Games to show:** **Quiz** (pick the right answer), **True or false**, **Picture Detective** (name what's in a picture) and **Memory Match** (match each picture with its name).
- **Easier games:** two answers instead of three, and three pairs instead of four in Memory Match.
- **Sounds for right and wrong answers** and **Read questions aloud.**
- **Keep score for two teams** (Classroom profiles only).

The child never picks a game; you send one. While a session is running, open that child's **Session** on the dashboard and press **Send Quiz**, **Send True or false**, **Send Picture Detective** or **Send Memory Match**. The game opens on the child's screen within a couple of seconds, or after the current video if one is playing. **Take back** cancels it before it's finished. A game fills the screen with big answer buttons for a remote or a finger, and a row of five stars at the top fills in gold for each right answer. A round is five questions with no timer. After each answer the host says whether it was right, the screen shows the right answer, a **Did you know?** line with the fact and its source, and the child chooses **Next question**. At the end it celebrates with confetti, up to three stars and a title such as **Rising Star!**, then offers only **Back to videos**; the game is then cleared and never starts again by itself. Reduced motion turns the confetti and pop-in off. When viewing time ends, the game closes with the session.

Some spots still show labeled art placeholders. They aren't a gallery of included illustrations. See [the art checklist](https://github.com/JPLuker/Montessori/blob/main/docs/ART-NEEDED.md).

Questions come only from the fact library, for the profile's grade and, in a classroom, its subjects. The 40 starter facts have prepared questions and false versions; the library facts don't yet. A fact without a prepared question becomes "Which topic is this fact about?", which needs facts from at least two subjects for an easier quiz and three for the normal one. True or false uses only false versions someone wrote; Montessori never changes a fact to make it false. If there isn't enough for a round, that game's button doesn't show.

Picture Detective and Memory Match use only the pictures you added to facts, so their buttons show once facts the profile can see have pictures of at least three different things. Picture Detective asks "What is in this picture?" with the other pictures' names as the wrong answers, three questions per round when you have three pictures and up to five with more. Memory Match deals face-down cards: each picture has a card with its name. The child turns two over; a match stays face up, and two that don't match stay up until the next press, so there's no timer and nothing to remember against the clock. Every picture shows its credit and license.

On a classroom screen with team scoring, the teacher picks the answer the class agrees on, then marks **Team A got it** or **Team B got it** before **Next question**.

<details class="extra-detail" markdown="1">
<summary>How to add games to a fact file</summary>

In a fact file, `quiz` looks like this. All parts are optional, but a question needs its answer and one to three wrong answers. Good wrong answers sound believable, so the right one isn't obvious, and a false version reads as a plain statement rather than a "no" or "never" sentence.

```json
{"text": "Owls can turn their heads about 270 degrees.", "subject": "Animals", "source": "Your source",
 "quiz": {"question": "How far can an owl turn its head?", "answer": "About 270 degrees", "wrong": ["About 90 degrees", "About 180 degrees"], "false": "Owls can turn their heads only about 90 degrees."}}
```

</details>

## Accessibility

Each profile can turn on captions, audio description, reduced motion, larger text and high contrast. Under **Discovery preferences**, a profile can also speak focused titles aloud with the device's voice. If you require captions or audio description, only videos you've marked as verified for them appear. The child viewer works with a TV remote, a keyboard and touch.

## Backups and updates

**Windows or Mac:** Stop Montessori before making a backup. Open **READ-ME-FIRST.txt** in your download folder to find the Montessori settings folder, then copy it somewhere safe. Back up your videos separately. To update, get a newer download from [the setup guide](../setup/#choose-your-device). Updating doesn’t replace your videos.

<details class="extra-detail" markdown="1">
<summary>Back up or update a Linux server</summary>

**Docker:** PostgreSQL stores the household data. Back up the database, the source media and the downloads volume or folder (including fact pictures) separately. Follow the [backup and recovery guide](https://github.com/JPLuker/Montessori/blob/main/docs/BACKUPS.md) to verify a restore before updating. Then, in the Montessori folder:

```sh
git pull
```

```sh
docker compose up -d --build
```

If you use the Snap override, keep the same Compose files you used to start the app. See the [changelog](https://github.com/JPLuker/Montessori/blob/main/CHANGELOG.md) for changes. If upgrading from a build with live TV, back up first. Channels, guides and live tuning were removed; Montessori now focuses on on-demand videos.

</details>

<span id="using-ai-to-help-manage-your-library"></span>

## Use AI? Try this

AI isn’t needed to set up Montessori. If you already use a chat assistant, copy a prompt below and replace the words in brackets. These prompts won’t connect to Montessori, change your settings, or approve videos.

Keep children’s names, passwords, PINs, pairing links and codes, local addresses, and logs out of the chat. Check the answer against the [setup guide](../setup/).

### Set up my first screen

```text
Help me set up Montessori. I have [Windows, Mac, or Linux] on the computer that holds my videos. I want to watch in a browser on [device]. Use the official setup guide: https://jpluker.github.io/Montessori/setup/. Ask me where I am in setup, then give me one step at a time. If you can't open the guide, ask me to paste the relevant public steps. Don't guess button names, ask for my pairing code, or suggest an Android app.
```

### Choose a time limit

```text
Help me choose a Montessori viewing session. I want watching to end [after one video, in a set number of minutes, or at a certain time]. Use https://jpluker.github.io/Montessori/use/#sessions. Tell me which option matches and what happens if a video won't fit in the time left. Keep it to three short steps.
```

### Decide what to review first

```text
Help me review these videos for children aged [age range]: [public video titles and creators]. Make a list of what to check for each one, such as scary scenes, ads in the video, or language that might not fit. Don't say a video is safe based on its title, thumbnail, or uploader. If you can't verify something, say I need to watch it. I decide what to approve.
```

### Work out why setup is stuck

```text
I'm setting up Montessori on [computer type] and trying to watch on [device and browser]. The last step that worked was [step], and the screen now says [error with personal details removed]. Use https://jpluker.github.io/Montessori/setup/. Start with one simple check I can undo. Don't ask me to share a password, PIN, pairing code, local web address, or log. Don't suggest turning off security or opening my home network to the internet.
```

<details class="extra-detail" markdown="1">
<summary>More prompts for your library and classroom</summary>

**Screen a show for a young child**

```text
I'm deciding whether a video is right for my [age]-year-old. The video is "[title]" from [creator or series]. Tell me what you know about its content, pacing, scary or upsetting moments, and anything parents commonly flag. Say clearly where you're unsure, and give me sources I can check. Don't guess if you don't know the episode.
```

**Find gaps in my library**

```text
Here is a list of video titles and their subjects from my child's library:
[paste the list]
My child is [age] and likes [interests]. Which subjects are thin or missing? Suggest kinds of videos to look for, not specific downloads, and explain why each would help.
```

**Choose subjects and age bands**

```text
For each title below, suggest one short subject (one or two words, no commas) and an age band. Use the same subject names wherever you can so similar videos group together. Mark anything you're unsure about.
[paste titles]
```

**Plan a classroom lesson**

```text
I teach grade [grade]. Plan a [minutes]-minute lesson on [topic] that mixes short videos and fun facts. I have these approved videos: [paste titles and lengths]. Put them in a sensible order, say where a fact card fits between videos, and suggest a question to ask after each video.
```

**Write fun facts I can import**

```text
Write [number] fun facts about [subject] for grades [from] to [to]. Each fact must be true, under 280 characters, and come from a reliable source I can check. Return only JSON in this format, with a real source name and link for each fact:
[{"text": "...", "subject": "[subject]", "grade_min": [from], "grade_max": [to], "source": "...", "url": "https://..."}]
Use 0 for kindergarten. Don't use commas in the subject.
```

Check each fact against its source before you import the file. You can hide any fact later.

**Find real pictures for fun facts**

```text
I'm adding pictures to fun facts for my child's video app. For each fact below, suggest where to find a real photo or drawing that is public domain or has a Creative Commons license, like NASA, the Library of Congress, the Smithsonian Open Access collection, Wikimedia Commons or Unsplash (free photos only, not Unsplash+). For each one, tell me what to search for, the page to look on, and what credit and license to write. Don't make, describe or suggest AI-generated pictures.
[paste facts]
```

Open each page yourself and check its license before you download the picture. Then use **Add picture** on the fact and copy the credit and license.

</details>
