# Lumen

<img src="assets/lumen-256.png" width="96" align="right" alt="Lumen icon">

**Designed and developed by Wesley Collins.**

A lightweight, console-style game launcher for Windows. Point it at the folder
where your games live and browse them from the couch with a keyboard, mouse or
controller.

- **Games from Steam, Epic Games and GOG** - Lumen finds the games you installed with those stores, with exact artwork and details
- **Game library from a folder** - or pick any directory and Lumen finds the games inside it
- **Your own artwork** - set a cover, background art and a transparent PNG logo per game, plus a global background
- **Game details fetched for you** - description, genre, developer, release date and any missing artwork are looked up online once and saved; if a game is not found, search by another name and pick the right match
- **Game hub** - scroll down on any game (or press down past Play) for its performance score, recommended settings for your PC, details, captures and options
- **Recommended settings** - compares your graphics card with the game's Steam requirements and suggests a preset, resolution, upscaling and frame-rate target
- **Performance score** - every play session gets a 0-100 score from its frame rate and smoothness
- **Free background music** - browse public-domain music (CC0 / Public Domain Mark only), save it in the background with progress and a notification, and play it as a background playlist
- **FPS counter** - a small pill over your game (top left, middle or right) with a green, amber or red dot
- **Sharp 4K backgrounds** - Lumen measures every candidate picture and picks the one that fills the screen best; choose another from a gallery
- **WhatsApp shortcut** - opens the WhatsApp app or WhatsApp Web from the top bar and the game overlay
- **In-game overlay** - press Ctrl+F10 (or the Xbox button / View + Menu) during play: a control bar appears over the game (which keeps running in front) to capture, switch the FPS counter, open WhatsApp or close the game
- **Game Library and favourites** - heart your favourites, filter by genre, sort by play time or performance, or let **Pick for me** choose
- **Control Center** - press the Xbox / PS button for music controls, controller and laptop battery, downloads and quick actions
- **Search** - one box for games, songs, videos and settings
- **Play time this week** - a small daily chart on every game's page
- **Your stats** - total play time, most-played games, favourite genres and play time month by month
- **Adaptive colour** - the screen takes on a soft tint from each game's artwork
- **Start with Windows and update notices** - open straight into Lumen when you sign in, and hear about new versions
- **Console-style interface** - sliding game row, cross-fading backgrounds, launch animation, adjustable vignette
- **Three button styles** - Console, Liquid Glass (translucent, frosted) or Custom (load your own CSS file)
- **Screenshots and recording** - global hotkeys that work inside games; GPU-encoded video
- **Films and music with covers and details** - read from song tags and looked up online (iTunes catalogue, Wikipedia); a film details page and a record-player style music view
- **Background music** while you browse, which stops when a game starts, with a now-playing pop-up that shrinks into a small animated pill
- **Start-up sound** - a built-in chime or your own audio file
- **Light on resources** - one small `.exe`, no bundled browser engine, and it gets out of the way while you play

![Lumen home screen](docs/screenshot.jpg)

| Game page | Game Library | Control Center |
| --- | --- | --- |
| ![Game page with performance score and recommended settings](docs/game-page.jpg) | ![Game Library with genre filters](docs/library.jpg) | ![Control Center](docs/control-center.jpg) |

Lumen is an independent open-source project and is not affiliated with any console maker.

## What's new in 2.0

- **Import from your stores.** Settings > General > *Find games* (or *Find installed games* on an
  empty library) lists everything installed with Steam (all your Steam library folders), the Epic
  Games Launcher and GOG Galaxy. Tick the games you want and add them in one go. Steam games are
  matched by their exact Steam ID, so artwork, details and recommended settings are always right.
  Epic games start through the Epic launcher so they are signed in, and Lumen still follows the
  game's window for the overlay, FPS counter and play time.
- **Your stats.** A new page (Game Library > *Stats*, the Control Center or Search) with total play
  time, this month, your longest daily streak, average performance score, play time by month, your
  five most-played games and favourite genres.
- **Adaptive colour.** The whole screen takes a soft tint from the selected game's artwork and
  fades smoothly between games. Turn it off in Settings > General.
- **Start with Windows.** Settings > General > System. Lumen opens when you sign in, so a PC hooked
  up to a TV starts like a console.
- **Update notices.** Lumen checks this repository's Releases once a day and tells you when a newer
  version is out. Settings > About has *Check now* and a download button. Nothing is installed
  without you.
- **Add games from the library.** The Game Library has an *Add games* button for store games,
  folders and single games.

## Getting started

1. Download `Lumen.exe` from the Releases page (or build it, see below) and run it.
2. Choose **Find installed games** to bring in everything from Steam, Epic Games and GOG, or
   **Scan a folder** and pick the folder that holds your games (for example `D:\Games`).
   Each sub-folder becomes a game.
3. Select a game and press **Enter** to play.

Windows may show a SmartScreen warning the first time because the file is not
code-signed: choose *More info -> Run anyway*.

Requirements: Windows 10 or 11 with Microsoft Edge (pre-installed) or Google Chrome.

### Controls

| Action | Keyboard | Controller |
| --- | --- | --- |
| Move | Arrow keys | D-pad / left stick |
| Select / play | Enter | A |
| Back | Esc | B |
| Options for the selected game or capture | O or right-click | Y |
| Switch between Games and Media | Tab | LB / RB |
| Settings | - | Start |
| Screenshot (works in games) | Ctrl + F11 | - |
| Start / stop recording (works in games) | Ctrl + F12 | - |
| Game overlay (during play) | Ctrl + F10 | Xbox button, or View + Menu together |
| Control Center (no game running) | F2, or click the clock | Xbox / PS button |
| Search | / or F3 | - |

Controllers: Xbox and other XInput pads are read natively by Lumen. PlayStation, Switch Pro
and generic DirectInput/HID pads work through the interface's own gamepad support (press a
button once so the pad is detected). Controller input is ignored while a game is in front.

### Artwork

Open a game's options (**O**) and choose **Set cover image**, **Set background art** or
**Set logo (PNG)**. A logo replaces the game's title text above the Play button; a PNG with a
transparent background looks best. When scanning, Lumen also picks up `cover.jpg` /
`poster.jpg`, `background.jpg` / `fanart.jpg` and `logo.png` (also `.png`, `.webp`) if they
sit in the game's folder.
The global background is under *Settings -> Appearance*.

### Game details

The first time you select a game, Lumen looks it up on the Steam store (and Wikipedia for
the description if Steam has no match) and saves the description, genre, developer and
release date in `config.json`. If the game has no cover, background or logo yet, those are
downloaded too, into `%APPDATA%\Lumen\art`. Nothing is fetched again afterwards unless you
choose **Refresh details online** in the game's options. Only the game's name is sent.
If a game is not found (or the wrong one is), open its options and choose **Find game
details…**: type the name the way stores spell it and pick the right result. Lumen remembers
that name for the game. Lumen also reads the product name stored inside the game's `.exe`,
which often finds games whose folder has an unusual name.
You can edit the description yourself, or turn the feature off under *Settings -> Library*.

### Films and music

Songs show the title, artist, album, year and cover stored in the file (MP3 and FLAC).
Anything missing, and films and series, are looked up once on the iTunes catalogue and
Wikipedia and cached in `%APPDATA%\Lumen\media.json`. File names like
`The.Matrix.1999.1080p.BluRay.mkv`, `Show.Name.S01E02.mkv` or `Artist - Title.mp3` are
understood. Open an item's options (**O**) to **Find details…** by another name or **Edit details**.

### Game hub, recommended settings and performance score

Press down past the Play button (or scroll down) on any game. The hub shows:

- **Performance**: each play session of at least a minute is scored 0-100 from its average
  frame rate (60 FPS earns full marks for speed) and smoothness (the "1% low", the frame rate
  of the slowest 1% of frames). Needs the frame-rate reader (see FPS counter below). Only time
  with the game in front counts. Turn it off under *Settings -> In-game FPS counter*.
- **Recommended settings**: Lumen reads your graphics card, processor, memory and screen
  from Windows, and compares the card with the game's minimum and recommended cards on its
  Steam page using a table of typical relative performance. It then suggests a preset,
  resolution, upscaling mode (DLSS, FSR or XeSS) and frame-rate target, and adjusts the
  advice after your sessions. It is an estimate; PCGamingWiki is linked for game-specific tips.
- **About**, **your captures** from that game (screenshots and recordings are named after the
  game you are playing), and quick **options**.

### Free background music

*Settings -> Sound & music -> Browse free music* searches [Openverse](https://openverse.org) and
shows only public-domain tracks (CC0 or the Public Domain Mark). Anything under any other
licence, mature content, very short clips, and anything that looks like a cover or remix of
someone else's song are filtered out. Preview a track, then **Save music**. Saving runs in the
background: progress shows in a pill in the top bar (hover it for each download), it carries on
if you close the browser, and a notification pops up when it is done. Saved tracks then offer
**Use music** (adds it to your background playlist and plays it) and **Delete music**.
Tracks go to `%APPDATA%\Lumen\Free music`, with a `credits.json` listing each track's
creator, licence and source page.

### Favourites and the Game Library

Press **O** (or **Y** on a controller) on a game and choose **Add to favourites**, or use the heart
on the game's details page. The **Game Library** (the grid tile at the end of the row) shows every
game with filters for **All**, **Favourites** and each genre you own, a search box, and sorting by
recently played, name, most played, recently added or best performance. *Settings -> General ->
Games row* sets the home row's order: recently played, favourites first, or A-Z.
**Pick for me** in the library chooses a game from whatever is showing, favouring ones you have
not played for a while.

### Search

The magnifier in the top bar (or **/**) searches games, songs and videos as you type, and jumps to
places such as Settings, Captures and Free music. With an empty box it lists recently played games.

### Control Center

Press the **Xbox / PS button** while no game is running (or **F2**, or click the clock) for a strip
along the bottom of the screen with: the song that is playing and its controls, your controllers'
and your laptop's battery, download progress, and shortcuts to search, screenshot, record, media,
the library, settings and power. Lumen also warns you when a controller or the laptop battery runs
low, and shows the laptop's battery next to the clock while it is unplugged.

### Play time this week

A game's **Your activity** card shows how long you played it over the last seven days, with a small
bar for each day.

### Background playlist

Background music is a playlist: songs play in order and loop, and stop while a game runs.
Hover the music pill in the top bar to see **Up next**, skip, jump to a song or remove one.
Reorder, add your own audio files or remove songs under *Settings -> Sound & music*.

### Settings

Settings are split into tabs (General, Sound & music, Gaming, Capture, Media folders, About).
Moving onto a tab with the arrows or a controller shows it straight away; Right goes into the
page and Left comes back to the tab you were on. Each section is a card, and longer
explanations appear in the help bar at the bottom for whichever row you are on.

### Power

The power button in the top bar offers **Sleep**, **Restart PC**, **Turn off PC** (both ask
first), **Exit Lumen** and fullscreen.

### In-game overlay

While a game runs, press **Ctrl + F10** (or the Xbox button, or View + Menu together on a
controller). A control bar appears at the bottom of the screen, drawn over the game: the game
stays in front and keeps running, nothing is minimised. Move with the arrow keys, D-pad or
mouse; Enter / A selects; Esc / B (or the same shortcut) closes it. It offers Resume,
Screenshot, Record, **FPS counter on/off**, WhatsApp, Lumen (opens the full interface) and
**Close game** (press twice). Close game first asks the game to close and ends it if it has
not closed within five seconds. While the bar is open the arrow keys, Enter and Esc go to it;
controller presses may also reach the game, as with other PC overlays. Like any overlay it
cannot appear over games in true exclusive fullscreen; borderless works.

### Backgrounds

Lumen measures each candidate background (Steam key art and screenshots at their original
upload size) and uses the one that fills a 4K 16:9 screen with the least enlargement. To pick
another, open the game's options and choose **Choose background art…**: a gallery shows each
picture's real resolution. *Settings -> Library -> Upgrade artwork* re-checks every background
Lumen downloaded earlier. Pictures you chose yourself are never replaced.

### FPS counter

A minimal pill over the running game shows its frame rate, with a green (55+), amber
(30-54) or red (under 30) dot. Choose its position (top left, middle or right) under
*Settings -> In-game FPS counter*. It hides while Lumen is in front, and is left out of
screenshots and recordings.

It uses [Intel PresentMon](https://github.com/GameTechDev/PresentMon) (free, MIT licence),
which reads the frame events Windows already records; nothing is injected into games.
Press **Download PresentMon** in Settings and Lumen fetches the console `PresentMon-*.exe`
(about 1 MB) from its official Releases page; you can also put it next to `Lumen.exe` or
choose it in Settings. The counter follows only windows of the game's own program (its
folder), so switching to a browser or chat app never moves it. Windows only lets approved accounts read these events: press
**Allow** in Settings once (it adds your account to the built-in *Performance Log Users*
group), then sign out and back in. Running Lumen as administrator also works.
Like any overlay, it cannot appear over games in exclusive fullscreen; borderless works.

If something misbehaves, Lumen keeps a log at `%APPDATA%\Lumen\lumen.log` and writes crash
details to `lumen-crash.log` in the same folder; attach both to a bug report.

### WhatsApp

The chat button in the top bar (and in the game overlay) opens the WhatsApp desktop app if
it is installed, otherwise WhatsApp Web in its own window, linked once with your phone.
Messages are not shown inside Lumen: WhatsApp offers no way for other apps to read or send
personal messages, and unofficial methods risk getting accounts banned.

### Custom button style

*Settings -> Appearance -> Button style -> Custom*, then **Create starter file**. That writes
`lumen-custom-style.css` to your Documents folder; edit it in any text editor. The same
template is in this repository as [`web/custom-template.css`](web/custom-template.css).

### Recording

Screenshots work out of the box and are saved as lossless PNG.

Recording uses [ffmpeg](https://ffmpeg.org). Install it with `winget install Gyan.FFmpeg`,
or drop `ffmpeg.exe` next to `Lumen.exe`, or point to it in *Settings -> Capture*.
Lumen captures the screen with the Desktop Duplication API and encodes on the graphics
card (NVIDIA NVENC, AMD AMF or Intel Quick Sync), falling back to x264 on the CPU.

- Recordings contain video only unless you enter a Windows recording device name
  (for example *Stereo Mix*) under *Settings -> Capture -> Recording audio device*.
- Games running in *exclusive* fullscreen can come out black; use borderless/windowed fullscreen.

### Performance

Lumen is a ~7 MB native program that draws its interface in a chromeless Edge window
instead of shipping its own browser engine. Under *Settings -> While a game is running*:

- **Freeze** (default): the interface stays open but stops all animation, drops the background and silences audio.
- **Close (max performance)**: the interface closes completely while you play and reopens when
  the game exits. Only the small background helper stays for the capture hotkeys.

Settings and your library are stored in `%APPDATA%\Lumen\config.json`.

## Building from source

You only need [Go](https://go.dev/dl/) 1.23 or newer. There are no other dependencies.

```bat
build.bat
```

or by hand:

```bat
go build -trimpath -ldflags "-s -w -H windowsgui" -o Lumen.exe .
```

Cross-compiling from Linux or macOS works too: `GOOS=windows GOARCH=amd64 go build ...`.
Pushing a tag such as `v1.0.0` makes the included GitHub Actions workflow build
`Lumen.exe` and attach it to a release.

### Icon and publisher details

`Lumen.exe` carries its icon, version and publisher details (Wesley Collins) in
`rsrc_windows_amd64.syso`, which Go links in automatically. It is generated by
`tools/make_icon.py` (draws `assets/lumen.ico`, needs Pillow) and
`tools/make_resources.py` (standard library only); re-run them after changing the icon,
the version in `main.go` or the details.

### Signing and the "Unknown publisher" warning

Windows shows a publisher name only for programs with an Authenticode signature from a
certificate it trusts. The icon and details above do not change that.

- **On your own PC:** run `Sign Lumen.cmd` (next to `Lumen.exe` in the release zip, or in
  `tools/`). It creates a personal "Wesley Collins" code-signing certificate, trusts it on
  this PC only, signs `Lumen.exe` and unblocks it. Re-run it after each new build.
- **For everyone else:** a publicly trusted certificate is needed, for example an OV code
  signing certificate from a certificate authority, or Azure Artifact Signing where your
  country is eligible. Even then, SmartScreen can warn about a new file until it has built
  up download reputation.

For interface work, run `go run . -no-browser` and open the printed address in a browser;
`-windowed` opens Lumen in a normal window instead of fullscreen.

### Project layout

| Path | What it is |
| --- | --- |
| `main.go` | Start-up, local server, interface window lifecycle |
| `api.go` | Everything the interface can ask for: library, launching, files, media |
| `library.go` | Settings, the game list and the folder scanner |
| `meta.go` | Online lookup of game details and missing artwork |
| `mediameta.go`, `tags.go` | Covers and details for music and films; MP3/FLAC tag reader |
| `overlay.go` | Launching games and the in-game overlay |
| `art.go` | Measuring and choosing high-resolution backgrounds |
| `fps.go`, `pill.go`, `pill_windows.go` | FPS counter: PresentMon reader and the on-screen pill |
| `advice.go`, `specs_*.go` | PC hardware detection and recommended settings |
| `ovdraw.go`, `ov_windows.go`, `gameoverlay.go` | The native in-game overlay |
| `freemusic.go` | Public-domain music search and download |
| `apps.go` | WhatsApp shortcut and the FPS-counter permission step |
| `power_*.go` | Sleep, restart and shut down |
| `battery_*.go` | Laptop and controller battery levels |
| `stores*.go` | Finds games installed with Steam, Epic Games and GOG |
| `updates.go`, `autostart_*.go` | Update notices and Start with Windows |
| `tools/`, `assets/` | Icon, Windows resources and the signing script |
| `capture.go` | Recording pipelines and hotkey actions |
| `platform_windows.go` | Windows-only pieces: screenshot, global hotkeys, XInput controllers, shell |
| `platform_other.go` | Stubs so the interface can be developed on other systems |
| `web/` | The interface: `index.html`, `app.css`, `app.js` (no frameworks) |

## Author

Lumen is designed and developed by **Wesley Collins**.

## License

MIT - see [LICENSE](LICENSE). Copyright (c) 2026 Wesley Collins.
