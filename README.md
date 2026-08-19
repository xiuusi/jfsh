# jfsh

> **This is a fork of [hacel/jfsh](https://github.com/hacel/jfsh).**
> Changes in this fork:
> - **Media library browsing**: Added a new "Libraries" tab to browse your Jellyfin media libraries directly. (Implemented by minimax-m2.7)
> - **Season navigation**: Browse TV series by season (Series → Seasons → Episodes) with season info display. (Implemented by deepseek-v4-pro)
> - **Manual segment skipping**: Press `Ctrl+s` in the mpv window to skip the current segment (intro, outro, etc.), independent of the `skip_segments` auto-skip configuration. (Implemented by opus 4.6)
> - **Media info display**: Shows resolution, codec, HDR info for movies and episodes in the description line. (Implemented by minimax-m2.7)
> - **Genre display**: Shows genres for movies, series, and videos in the description line. (Implemented by deepseek-v4-pro)
> - **Sorting**: Cycle sort order between default, name, date, and rating with `s`. (Implemented by deepseek-v4-pro)
> - **Search filters**: Filter search results by media type and watched status with `t`. (Implemented by deepseek-v4-pro)
> - **TUI settings**: Edit host, credentials, device, and skip segments from within the app with `c`. (Implemented by deepseek-v4-pro)

[中文说明](README_zh.md)

A terminal-based client for [Jellyfin](https://jellyfin.org) that lets you browse your media library and play videos via [mpv](https://mpv.io).
Inspired by [jftui](https://github.com/Aanok/jftui).

![Demo](demo/demo.gif)

## Features

- Uses _your_ mpv config!
- Resumes playback!
- Tracks playback progress and updates jellyfin!
- Automatic and manual segment (intro, etc.) skipping!
- **Library browsing**: Browse your media libraries via the Libraries tab!
- **Season navigation**: Browse TV series by season (Series → Seasons → Episodes)!
- **Media info display**: Shows resolution, codec, HDR info for movies and episodes!
- **Genre display**: Shows genres for movies, series, and videos!
- **Sorting**: Sort lists by name, date, or rating!
- **Search filters**: Filter search results by media type and watched status!
- **TUI configuration**: Edit host, credentials, device, and skip segments from within the app!
- No mouse required!

## Installation

### Prerequisites

- A running [Jellyfin](https://jellyfin.org) instance.
- [mpv](https://mpv.io) available in PATH.
- [Go](https://go.dev) 1.23 or later.

```sh
git clone https://github.com/xiuusi/jfsh.git
cd jfsh
go build -o jfsh .
```

Move the built binary to a directory in your PATH, e.g.:

```sh
mv jfsh ~/.local/bin/
```

## Usage

1. **Start jfsh**

   ```sh
   jfsh
   ```

2. **Login**

   On first launch, you'll be prompted to enter:

   - **Host**: e.g., `http://localhost:8096`
   - **Username**
   - **Password**

3. **Play Media**

   - Select an item and press **Enter** or **Space** to play it.
   - `mpv` will launch and begin streaming.

4. **Navigate tabs**

   - **Resume**: Continue watching (incomplete media)
   - **Next Up**: Next episode of TV series
   - **Recently Added**: Recently added media
   - **Libraries**: Media library list
   - **Search**: Search

5. **Browse libraries**

   - Switch to the **Libraries** tab to view all media libraries
   - Select a library and press **Enter** to browse its contents
   - For series, select to view **Seasons**, then select a season to view episodes
   - Select a specific item (movie, episode) and press **Enter** to play
   - Press **Esc** or **Backspace** to go back

6. **Quit**

   - Press **`q`** at any time to exit jfsh.

7. **Edit settings**

   - Press **`c`** to open the settings screen and edit host, username,
     password, device, and skip segments. Changes are saved to the
     configuration file. Press **Esc** to cancel without saving.

## Keyboard shortcuts

| Key | Action |
| --- | --- |
| `↑`/`↓` or `j`/`k` | Move selection |
| `pgup`/`pgdn` or `b`/`f` or `u`/`d` | Page up / down |
| `g` / `G` | Go to start / end of list |
| `←`/`→` or `h`/`l` | Previous / next tab |
| `enter` / `space` | Select / play |
| `esc` / `backspace` | Go back (also cancels search/filter input) |
| `/` | Search (Search tab) or filter the current list by title/description |
| `s` | Cycle sort: Default → Name → Date → Rating |
| `t` | Cycle search filter: All → Movie → Series → Episode → Watched → Unwatched |
| `w` | Toggle watched status |
| `r` | Refresh |
| `c` | Settings |
| `?` | Show full help |
| `q` | Quit |
| `ctrl+c` | Quit (stops playback first if playing) |
| `ctrl+s` (in mpv) | Manually skip the current segment |

## Configuration

By default, the configuration file is stored in `$XDG_CONFIG_HOME/jfsh/jfsh.yaml`. If `$XDG_CONFIG_HOME` is not set it defaults to:

- **Linux**: `~/.config/jfsh/jfsh.yaml`
- **macOS**: `~/Library/Application Support/jfsh/jfsh.yaml`
- **Windows**: `%APPDATA%/jfsh/jfsh.yaml`

```yaml
host: http://localhost:8096
username: me
password: hunter2
device: mycomputer # Device name to report to jellyfin (default: hostname)
skip_watched_reporting: true # Don't report playback records when replaying watched movies/episodes (default: true)
skip_segments: # Segments to automatically skip (default: [])
  - Recap
  - Preview
  - Intro
  - Outro
```

All of these values can also be edited from within the TUI by pressing `c`
to open the settings screen.

### Replaying watched items

By default, when a movie or episode that is already marked as watched is played again, jfsh does not report playback start, progress, or stop to Jellyfin, so the server's watched status, play count, last played date, and resume position are not changed by the replay; the video itself still plays normally. Set `skip_watched_reporting` to `false` in the configuration file to restore the previous behavior. This rule only applies to single movies/episodes played directly from a list, not to episode playlists started from a season.

### Segment skipping

By default, no segments are automatically skipped. To enable skipping segments you must add `skip_segments` to the configuration file. Possible values for `skip_segments` are the segment types in Jellyfin which are: `Unknown`, `Commercial`, `Preview`, `Recap`, `Outro` and `Intro`.

You can also manually skip the current segment by pressing **`Ctrl+s`** in the mpv window. This works for all segment types regardless of `skip_segments` configuration — if the current playback position is inside any segment, it will seek to the end of that segment.
