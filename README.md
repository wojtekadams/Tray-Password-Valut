# Tray Password Vault

<img src="logo.png" alt="Tray Password Vault logo" width="128">

A password manager for Windows 11 that lives in the system tray and uses KeePass
(`.kdbx`) files. Download `TrayPasswordVault.zip` from Releases and run the exe.

Website: https://wojtekadams.github.io/Tray-Password-Valut/

## Usage

On first run, pick or create a database. The app starts with Windows and asks for the
password once. The shortcut (`Win+W` by default, changeable in the tray menu's Options) opens
the popup.

| Input | Action |
| --- | --- |
| Typing | Search |
| Click password, Enter | Copy password (cleared from clipboard after 30 s) |
| Click login, Ctrl+U | Copy login |
| Ctrl+N, **+** | Add entry |
| Ctrl+E | Edit the selected entry |
| Right-click | Menu to copy, edit or add |
| Esc | Hide |

The tray menu's **Options** hold the database, the master password (while unlocked), the
shortcut, starting with Windows, the theme (dark, light or as Windows) and how passwords are masked in the list.

## Notes

- Supports KDBX 3.1–4.1. Key files and hardware keys are not supported.
- Saving keeps a backup as `<database>.kdbx.bak`. Changing the master password replaces
  that backup with the new file, so no copy left by the app opens with the old password
  (older copies in sync history or other backups still do).
- The vault locks when the screen locks or the system sleeps.
- The exe is not signed, so SmartScreen may warn on first launch.

## Building

```sh
go install github.com/tc-hib/go-winres@v0.3.3
go-winres make --arch amd64 --out cmd/traypasswordvault/rsrc
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -s -w" -o TrayPasswordVault.exe ./cmd/traypasswordvault
```

## License

[MIT](LICENSE)
