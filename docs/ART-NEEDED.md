# Art needed

Montessori ships no AI-made pictures or characters. Every illustration below is a labeled placeholder
(a dashed box that says **Art needed**) until Joseph adds his own art. Each placeholder is the
`ArtPlaceholder` component in `web/src/ArtPlaceholder.tsx`, marked with `data-art="<spot>"`, so a
search for the spot name finds every place it's used.

Plain interface parts stay as they are: buttons, the five progress stars, the end-screen stars, the
confetti pieces, background colors, the Montessori wordmark (text in the Jua font), and the ✓ and ✗ marks.

| Spot (`data-art`) | Where it shows | Size on screen | States or versions | Replaced |
| --- | --- | --- | --- | --- |
| `game-host` | Games: beside every question, and on the end screen | About 84–210 px wide on the question screen, 120–260 px on the end screen, taller than wide (about 16:17) | `idle`, `think` (waiting for an answer), `happy` (right answer), `oops` (wrong answer), `cheer` (end screen); shown as `data-state` | The "Telly" TV character drawn in code in 0.39.0 |
| `welcome-picture` | Parent sign-in and Dashboard headings | About 58 × 42 px | One | A small toy TV drawn in CSS |
| `ending-night` | Child's screen when viewing time is over (hidden with a quiet ending) | About 112 × 88 px on a dark blue background | One | A crescent moon and stars drawn in CSS |
| `ready-screen` | Child's screen after linking, before a session starts (“Ready when you are”) | About 112 × 88 px on a dark blue background | One | New in 0.53.0 |
| `setup-welcome` | First setup screen, above “Welcome to Montessori” | About 230 × 172 px (4:3) on a phone, up to 256 × 192 px on a computer | One | New in 0.50.0 |
| `setup-done` | Last setup screen when some steps were skipped (“Nice work. You’re nearly there”) | About 230–256 px wide (4:3) | One. When every step is done, a ✓ with confetti shows instead | New in 0.50.0 |

## Not AI-made, kept for now

- **App icon** (`web/public/icon-192.png`, `icon-512.png`): Google's Material Design play-circle icon under Apache 2.0 (see `web/public/ICON-LICENSE.txt`). Replace it with your own icon when you have one.
- **Profile avatars and topic badges**: emoji from the device's own emoji font (☀️ 🌙 ⭐ 🍃 🐟, and 🚀 🐠 🌳 and others by subject). They look different on each device. Swap them for your own pictures if you'd like one look everywhere.

## Docs

The site uses real screenshots of Montessori with a demo household, not mascot art.

- The ending-screen screenshot was taken out of the setup guide because it showed the drawn moon. Add a new one once `ending-night` has real art.

## Adding art

Put the files in `web/public/art/` (SVG or PNG; PNG at twice the largest size above), then swap the
`ArtPlaceholder` for an `<img>` with empty `alt` (the art is decorative) in the same spot. For
`game-host`, one file per state keeps the reactions.
