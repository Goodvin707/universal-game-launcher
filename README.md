# Polka

A Windows game launcher written in Go. The registry, the process list, and launches go through ordinary Windows calls. No PowerShell. No Electron.

<img width="1118" height="696" alt="image" src="https://github.com/user-attachments/assets/6d8e4d60-697b-4df0-9dcc-450de594f806" />


## Build in PowerShell

You need [Go 1.22+](https://go.dev/dl/) and Windows 10 or 11. WebView2 is already there with Edge. If the window cannot be created, Polka opens in the browser at `127.0.0.1`.

```powershell
cd path\to\repository
go build -ldflags="-H windowsgui -s -w" -o polka.exe .\cmd\polka
.\polka.exe
```

A path without spaces is easier, for example `C:\src\polka`.

Launch at startup is written to `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, not as a script.

## What gets scanned

| Source | How |
| --- | --- |
| Steam | Registry `Valve\Steam`, `libraryfolders.vdf`, `appmanifest_*.acf`. Launch with `steam://run/<appid>`. The update bit in the manifest shows a label and does not block launch. |
| Epic | `%ProgramData%\Epic\EpicGamesLauncher\Data\Manifests\*.item` and `AppDataPath` from the registry |
| GOG | `HKLM\...\GOG.com\Games` and `goggame-*.info` |
| Xbox | `XboxGames` folders on fixed drives and `ModifiableWindowsApps`, file `MicrosoftGame.config` |
| Shortcut | The current desktop only |
| Folder | Directories from settings, one game per subfolder |

If the Steam client is missing, you get a notice. The other sources are still read. "Running" is set when a process is an exe from the game folder. The process list comes from Toolhelp. A process that cannot be opened does not stop the scan.

## Check without Windows

```bash
go test ./...
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o polka.exe ./cmd/polka
```

The second command also works on Linux. It produces a Windows `polka.exe`.
