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
> - **Watched replay protection**: Replaying an already watched movie/episode no longer changes its watched status, play count, or resume position by default.
> - **Authenticated streams**: Stream and subtitle URLs include the API token, so servers that require authentication work with mpv.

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
- [Go](https://go.dev) 1.23 or later (only when building from source).

#### Install from AUR

On Arch Linux, jfsh can be installed from the [AUR](https://aur.archlinux.org/packages/jfsh)

```sh
yay -S jfsh
```

#### Install with Nix

Run jfsh directly from GitHub:

```sh
nix run github:xiuusi/jfsh
```

Or install it into your user profile:

```sh
nix profile install github:xiuusi/jfsh
```

The Nix package uses an existing `mpv` from `PATH` when available and provides
the packaged `mpv` as a fallback.

#### Download a release

Download the latest pre-built binary for your platform from the [releases page](https://github.com/hacel/jfsh/releases/latest).

#### Install via go

```sh
go install github.com/xiuusi/jfsh@latest
```

#### Build from source

```sh
git clone https://github.com/xiuusi/jfsh.git
cd jfsh
go build -o jfsh .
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

   The password is only used to obtain an access token and is never written to
   disk. The token and device ID are stored in `$XDG_STATE_HOME/jfsh/state.yaml`.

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
     password, device, and skip segments. Press **Esc** to cancel without
     saving.
   - The password field is only used when jfsh needs to authenticate again. It
     is never saved; leave it blank to keep the current session. Changing the
     host or username requires the password.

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
device: mycomputer # Device name to report to jellyfin (default: hostname)
password_file: /run/secrets/jfsh-password # Optional runtime secret file
skip_watched_reporting: true # Don't report playback records when replaying watched movies/episodes (default: true)
skip_segments: # Segments to automatically skip (default: [])
  - Recap
  - Preview
  - Intro
  - Outro
```

When no reusable token or `password_file` is available, jfsh prompts for the
password. Passwords are never stored by jfsh. Authentication tokens and the
generated device ID are stored in `$XDG_STATE_HOME/jfsh/state.yaml`.

All of these values can also be edited from within the TUI by pressing `c`
to open the settings screen.

### Home Manager

The flake exports `homeManagerModules.default`. Import it into a standalone
Home Manager configuration or under `home-manager.users.<name>` in NixOS:

```nix
{
  imports = [ inputs.jfsh.homeManagerModules.default ];

  programs.jfsh = {
    enable = true;

    settings = {
      host = "https://jellyfin.example.com";
      username = "me";
      device = "mycomputer";
      skipSegments = [
        "Recap"
        "Intro"
        "Outro"
      ];
    };

    passwordFile = "/run/secrets/jfsh-password";
  };
}
```

Add jfsh to the consuming flake and share its existing inputs:

```nix
inputs.jfsh = {
  url = "github:xiuusi/jfsh";
  inputs.nixpkgs.follows = "nixpkgs";
  inputs.home-manager.follows = "home-manager";
};
```

`passwordFile` must be an absolute runtime path. It is a string rather than a
Nix path so the password is not copied into the Nix store. The file can be
provided by a secret manager such as sops-nix or agenix. Omit it to enter the
password interactively on first authentication.

### Migrating existing configuration

The legacy `password`, `token`, `user_id`, `device_id`, and `client_version`
configuration keys are migrated automatically: the token, user ID, and device
ID move to `$XDG_STATE_HOME/jfsh/state.yaml`, while the settings file is
rewritten without those keys. The legacy plaintext password is dropped and is
never migrated; if the saved token has expired you will be asked for the
password again. Existing `host`, `username`, `device`, and `skip_segments`
settings continue to work.

### Replaying watched items

By default, when a movie or episode that is already marked as watched is played again, jfsh does not report playback start, progress, or stop to Jellyfin, so the server's watched status, play count, last played date, and resume position are not changed by the replay; the video itself still plays normally. Set `skip_watched_reporting` to `false` in the configuration file to restore the previous behavior. This rule only applies to single movies/episodes played directly from a list, not to episode playlists started from a season.

### Segment skipping

By default, no segments are automatically skipped. To enable skipping segments you must add `skip_segments` to the configuration file. Possible values for `skip_segments` are the segment types in Jellyfin which are: `Unknown`, `Commercial`, `Preview`, `Recap`, `Outro` and `Intro`.

You can also manually skip the current segment by pressing **`Ctrl+s`** in the mpv window. This works for all segment types regardless of `skip_segments` configuration — if the current playback position is inside any segment, it will seek to the end of that segment.
