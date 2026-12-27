# GTA 6 Playtime Calculator

See how long you have played each of your GTA 6 saves, split by Jason and Lucia, with lots of stats about how you played.

![The app with example saves](screenshot.png)

## What it shows

For each save you see the total playtime, the time as Jason and as Lucia, 100% completion and story completion. The tabs below have the details:

| Tab | What is in it |
|---|---|
| Jason and Lucia | Their time together, and a head-to-head in fighting, crime, lifestyle, money and travel |
| Favorites | Your most used cars, weapon, boat, aircraft, food, drink and places |
| Road to 100% | How far you are in each part of 100% completion |
| Progress | What changed since an earlier save of the same playthrough |
| Trouble | Wanted levels, escapes from the cops, deaths and arrests |
| Combat | Who you killed and how, and shots fired |
| Getting around | Time and distance in vehicles and on foot, and stolen vehicles |
| Garage | Garages, registered vehicles, resprays and refuels |
| Money | What you earned, spent, lost and robbed |
| Fences | What you sold to fences, and how much each of them paid you |
| Lifestyle | Gym, masks, Zombix and animals |

**Wrapped** turns a save into an animated story, with a picture to share at the end.

## Use it

**There is nothing to install.** The app is a single file for 64-bit Windows 10 or 11, and it needs no setup, no admin rights and no other programs.
It opens in Edge, which comes with Windows, or in Chrome or your default browser.

1. Download `GTA6Playtime.exe` from the [latest release](https://github.com/NottyNo/GTA6-Playtime-Calculator/releases/latest) and double-click it.
2. Choose the folder with your saves. The app remembers it and opens it by itself next time. You can also open or drop single files.
3. Pick a save from the list, switch between the tabs, or click **Wrapped**.

Emulator saves are files named `0` inside folders that start with `SARC`. Decrypted PS5 saves should work too, but this is untested.

The app only reads your saves, and they never leave your PC. It stores one thing, the path of your folder, in
`%APPDATA%\GTA 6 Playtime\folder.txt`. When it starts, it asks GitHub for the number of the newest release, so it can
tell you when there is a new version. Nothing about you or your saves is sent, and the app also works without internet.

The program isn't signed, so Windows may show a "Windows protected your PC" warning. To start it anyway, click
**More info**, then **Run anyway**.

## Build it yourself (only for developers)

Players can skip this. To build the app you need [Go](https://go.dev/dl/) 1.25 or newer, and nothing else.

```
go test .
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o GTA6Playtime.exe .
```

In PowerShell, run `go build -trimpath -ldflags "-s -w -H windowsgui" -o GTA6Playtime.exe .` instead of the second line.

For a new release, raise `version` in `web/index.html` and tag the release with the same number, such as `v1.18`.

`rsrc_windows_amd64.syso` holds the program's icon and version. To change them, edit `web/icon.png` and run
[go-winres](https://github.com/tc-hib/go-winres):

```
go-winres simply --icon web/icon.png --manifest gui --arch amd64
```

## How it works

| File | What it does |
|---|---|
| `save.go` | Decrypts and unpacks a save and reads its playtime stats |
| `folder.go` | Remembers the save folder and reads the saves in it |
| `dialog_windows.go` | Shows the Windows folder dialog |
| `main.go` | Serves the window on a local port and quits when it closes |
| `web/` | The window. `names.js` holds the names of vehicles, weapons and places |

The save format, its key and the stat ids come from the work of
[GTA-6-Save-decrypt](https://github.com/alfizari/GTA-6-Save-decrypt),
[gta6-save-cli](https://github.com/appdoze/gta6-save-cli) and
[gta-vi-save-tools](https://github.com/Twiggy4K/gta-vi-save-tools).

The names in `web/names.js` come from Save Garage and stay under its terms, see [names-NOTICE.txt](web/names-NOTICE.txt).
Based on Save Garage by NotHGM (https://github.com/NotHGM/save-garage)
The list is a changed copy. This app is not Save Garage and is not made, checked or supported by NotHGM.

## License

[GPL-3.0](LICENSE). This is a fan project, not affiliated with Rockstar Games or Take-Two Interactive.

portwatch-verify-lyieareroski
