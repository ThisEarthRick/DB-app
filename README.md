# MCD/MLD Studio

MCD/MLD Studio is a small desktop app for data models. It runs a local server and opens its interface in your browser. You can draw MCD and MLD models, import `.loo` and `.json` schemas or `.sql` scripts, and export `.loo` files and SQL scripts.

## Download

1. Open the release page: <https://github.com/ThisEarthRick/DB-app/releases>.
2. Download the file for your system:
   - Linux (Debian, Ubuntu): `mcd-mld-studio-linux.deb`
   - Linux (other): `mcd-mld-studio-linux.tar.gz`
   - macOS: `mcd-mld-studio-macos.zip`
   - Windows: `mcd-mld-studio-windows.zip`
3. If the release page has no files, open <https://github.com/ThisEarthRick/DB-app>, select **Code > Download ZIP**, and build the app from source.

Source builds need Go 1.22 or newer.

## Linux

### Debian and Ubuntu (recommended)

1. Download `mcd-mld-studio-linux.deb`.
2. Double-click the file to open it with your software installer, then click **Install**.
3. Open **MCD/MLD Studio** from your app menu.

To install from a terminal, run this command in the download folder:

```bash
sudo apt install ./mcd-mld-studio-linux.deb
```

### Other Linux systems

1. Download `mcd-mld-studio-linux.tar.gz`.
2. Extract the archive.
3. Double-click `install-linux.sh` and choose **Run**.
4. Open **MCD/MLD Studio** from your app menu.

To extract and install from a terminal, run these commands in the download folder:

```bash
tar -xzf mcd-mld-studio-linux.tar.gz
./install-linux.sh
```

`install-linux.sh` installs the app for your user. It adds the icon, the app menu entry, and the `.loo` and `.sql` file associations. To remove the app, run `uninstall-linux.sh` from the extracted folder.

### Build from source

1. Download and extract the source.
2. Open a terminal in the source folder.
3. Run `./scripts/install-linux.sh`.

This builds the app and installs it for your user. Then open **MCD/MLD Studio** from your app menu. To build only, run `./scripts/package-linux.sh`. The binary is in `dist/linux/mcd-mld-studio`.

## macOS

### Use a released archive

1. Download `mcd-mld-studio-macos.zip`.
2. Open the zip file. This creates `MCD-MLD Studio.app`.
3. Move `MCD-MLD Studio.app` to your Applications folder.
4. Open `MCD-MLD Studio.app` from Applications.
5. If macOS blocks the app, right-click or Control-click the app, choose **Open**, then choose **Open** again.

The app starts a local server and opens the interface in your browser.

### Build from source

1. Download and extract the source.
2. Open a terminal in the source folder.
3. Run `./scripts/package-macos.sh`.
4. Open the app: `open "dist/MCD-MLD Studio.app"`.

To install it, move `dist/MCD-MLD Studio.app` to your Applications folder.

## Windows

### Install the app (recommended)

1. Download `mcd-mld-studio-windows.zip`.
2. Open the zip file and extract all files to a folder.
3. Double-click `install-windows.bat`.
4. If Windows shows a security warning, select **More info**, then **Run anyway**.
5. Open **MCD/MLD Studio** from the Start Menu.

`install-windows.bat` installs the app for your user. It adds the Start Menu shortcut and registers the `.loo` and `.sql` file associations. To remove the app, double-click `uninstall-windows.bat` from the extracted folder.

### Run without installing

1. Download `mcd-mld-studio-windows.zip`.
2. Open the zip file and extract `mcd-mld-studio.exe`.
3. Double-click `mcd-mld-studio.exe`.
4. If Windows shows a security warning, select **More info**, then **Run anyway**.

The app starts a local server and opens the interface in your browser.

### Build from source

1. Download and extract the source.
2. Open PowerShell in the source folder.
3. Run:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\install-windows.ps1
```

This builds the app if needed, then installs it for your user with a Start Menu shortcut. If the built exe is missing, the script needs Go 1.22 or newer to build it.

## Build release archives

Push a version tag such as `v0.1.0`. GitHub Actions runs `.github/workflows/release.yml`, builds the packages, and adds them to the release page:

- `mcd-mld-studio-linux.deb`
- `mcd-mld-studio-linux.tar.gz`
- `mcd-mld-studio-macos.zip`
- `mcd-mld-studio-windows.zip`

To build them on your computer, run `./scripts/package-release.sh` in the source folder. It writes the archives to `dist/release/`.

## Stop the app and find your data

Click **Quitter** in the top bar to stop the local server. The app saves your work automatically. Your data stays on your computer:

- **Linux:** `~/.config/mcd-mld-studio/mcd-mld-studio.json`
- **macOS:** `~/Library/Application Support/mcd-mld-studio/mcd-mld-studio.json`
- **Windows:** `%APPDATA%\mcd-mld-studio\mcd-mld-studio.json`
