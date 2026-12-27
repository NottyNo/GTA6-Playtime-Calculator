# GTA 6 Playtime Calculator

See how long you have played each of your GTA 6 saves, split by Jason and Lucia,
plus a few facts such as the time spent driving, wanted or holding hands, and what you stole and spent.

![The app with example saves](screenshot.png)

## Use it

1. Start `GTA6Playtime.exe` ([build it](#build-it) first). It opens in an Edge or Chrome window.
2. Choose the folder with your saves. The app remembers it and opens it by itself next time. You can also open or drop single files.
3. Click **Wrapped** for a full-screen story about the save, with a picture to share at the end.

Emulator saves are files named `0` inside folders that start with `SARC`. Decrypted PS5 saves should work too.

The app only reads your saves, and they never leave your PC. It stores one thing, the path of your folder, in
`%APPDATA%\GTA 6 Playtime\folder.txt`. The program isn't signed, so Windows may show a
"Windows protected your PC" warning.

## Build it

You need [Go](https://go.dev/dl/) 1.25 or newer, and nothing else.

```
go test .
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o GTA6Playtime.exe .
```

In PowerShell, run `go build -trimpath -ldflags "-s -w -H windowsgui" -o GTA6Playtime.exe .` instead of the second line.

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
| `web/` | The window |

The save format, its key and the stat ids come from the work of
[GTA-6-Save-decrypt](https://github.com/alfizari/GTA-6-Save-decrypt),
[gta6-save-cli](https://github.com/appdoze/gta6-save-cli) and
[gta-vi-save-tools](https://github.com/Twiggy4K/gta-vi-save-tools).

## License

[GPL-3.0](LICENSE). This is a fan project, not affiliated with Rockstar Games or Take-Two Interactive.
