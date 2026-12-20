# enginex-rbconvert

Standalone CLI tool that converts a Rekordbox-prepared USB/SD drive into an Engine DJ library, while keeping the Rekordbox export intact.

Both databases can coexist on the same drive:

- `PIONEER/rekordbox/*` is left untouched (Rekordbox / CDJ use).
- `Engine Library/Database2` and `Engine Library/Artwork` are rebuilt from scratch (Engine DJ use).

The Engine database is built in a local temporary directory and copied to the drive only after it is built and passes an SQLite integrity check.

## What it does

- Reads Rekordbox exports from a mounted drive:
  - **OneLibrary**: `PIONEER/rekordbox/exportLibrary.db` or `exportOneLibrary.db` (including SQLCipher4-encrypted exports)
  - **Device Library**: `PIONEER/rekordbox/export.pdb`
- Source selection:
  - if only OneLibrary exists: uses OneLibrary
  - if only `export.pdb` exists: uses `export.pdb`
  - if both exist: uses **OneLibrary** by default and prints a notice; pass `--pdb` to force `export.pdb`
  - `--pdb` with no `export.pdb`: exits with an error (the drive is not modified)
- Replaces only these folders on the target drive:
  - `Engine Library/Database2`
  - `Engine Library/Artwork`
- Any existing Engine DB in those folders is deleted and recreated.
- Does **not** modify `PIONEER/` or audio files.
- Converts playlists/folders, hot cues, memory cues/loops, beatgrid, tempo, key/BPM metadata, artwork, and waveform/overview data when available.

## Requirements

- A Rekordbox-exported USB/SD drive mounted on your computer (the drive must contain `PIONEER/rekordbox/exportLibrary.db` or `PIONEER/rekordbox/export.pdb`).
- The drive must be writable.
- For building from source: Go installed (use a recent Go version compatible with `go.mod`; CGO is not required).

## Download / Build

Prebuilt binaries can be named as you prefer. The examples below use these names:

- Windows: `enginetoo.exe`
- macOS Apple Silicon: `enginetoo-darwin-arm64`
- macOS Intel: `enginetoo-darwin-amd64`

### Build from source

```sh
git clone <this-repo-url>
cd enginetoo
```

Build a native binary on the same OS/arch:

```sh
go build -trimpath -ldflags="-s -w" -o enginetoo ./cmd/enginex-rbconvert
```

Cross-compile (from macOS/Linux/Windows shell with Go installed):

```sh
# Windows (x64)
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o enginetoo.exe ./cmd/enginex-rbconvert

# macOS Apple Silicon
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o enginetoo-darwin-arm64 ./cmd/enginex-rbconvert

# macOS Intel
GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o enginetoo-darwin-amd64 ./cmd/enginex-rbconvert

# Linux (x64)
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o enginetoo-linux-amd64 ./cmd/enginex-rbconvert
```

Notes:

- `CGO_ENABLED=0` produces a static Go binary (no C toolchain needed).
- On Windows PowerShell, set env vars like this:

```powershell
$env:GOOS="windows"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
go build -trimpath -ldflags="-s -w" -o enginetoo.exe ./cmd/enginex-rbconvert
```

## Run without building a binary (Go installed)

You can run directly from source:

```sh
go run ./cmd/enginex-rbconvert --drive "/Volumes/REKORDBOX"
```

Windows PowerShell:

```powershell
go run ./cmd/enginex-rbconvert --drive E:```

## Run on macOS

1. Plug in the Rekordbox USB/SD drive and make sure it is mounted.
2. Find the drive path. Common locations:

   ```sh
   ls /Volumes
   ```

   Example drive path: `/Volumes/REKORDBOX`

3. Open Terminal and run the tool (or use `go run` as shown above):

   ```sh
   chmod +x ./enginetoo-darwin-arm64
   ./enginetoo-darwin-arm64 --drive "/Volumes/REKORDBOX"
   ```

   Intel Mac:

   ```sh
   chmod +x ./enginetoo-darwin-amd64
   ./enginetoo-darwin-amd64 --drive "/Volumes/REKORDBOX"
   ```

4. Safely eject the drive after the command prints `Done`.

### macOS Gatekeeper note

If macOS blocks an unsigned downloaded binary ("developer cannot be verified"), either:

- Right-click the binary in Finder, choose **Open**, then confirm; or
- Remove quarantine attribute in Terminal:

  ```sh
  xattr -d com.apple.quarantine ./enginetoo-darwin-arm64
  ```

Run the `xattr` command only for a binary you trust.

## Run on Windows

1. Plug in the Rekordbox USB/SD drive and note its drive letter (for example `E:`).
2. Open **Command Prompt** or **PowerShell** in the folder containing `enginetoo.exe`.
3. Run:

   ```powershell
   .\enginetoo.exe --drive E:\
   ```

   Command Prompt:

   ```bat
   enginetoo.exe --drive E:\
   ```

4. Safely eject the drive after the command prints `Done`.

### Windows SmartScreen note

If Windows SmartScreen warns about an unsigned executable, click **More info** and then **Run anyway** only if you trust the binary/source you built.

## Usage

```text
enginetoo --drive <path> [--pdb] [--keep-temp]
```

Options:

- `--drive <path>`: path to the mounted USB/SD drive root (required). This should be the volume that contains `PIONEER/rekordbox/...`.
- `--pdb`: force using `PIONEER/rekordbox/export.pdb` (Device Library) instead of OneLibrary.
- `--keep-temp`: keep the local temporary build directory for debugging.

Examples:

```sh
# Auto-select source (OneLibrary preferred when both exist)
enginetoo --drive /Volumes/REKORDBOX

# Force Device Library export.pdb
enginetoo --drive /Volumes/REKORDBOX --pdb

# Windows
enginetoo.exe --drive E:\
```

## Expected output

The tool prints progress logs and a summary like:

```text
Source:     PIONEER/rekordbox/exportLibrary.db
Tracks:     1234
Playlists:  25
Degraded:   0
Artwork:    900
Overviews:  1200
Database:   /Volumes/REKORDBOX/Engine Library/Database2/m.db
Done. Rekordbox export was left untouched.
```

If both exports exist and `--pdb` is not set, it also prints a notice that OneLibrary is being used.

## Safety / behavior

- Only `Engine Library/Database2` and `Engine Library/Artwork` are replaced on the target drive.
- Existing Engine database files in those folders are removed and recreated from scratch.
- `PIONEER/` Rekordbox export files and audio files are not modified.
- The database is built locally in a temp directory first, then copied to the drive.
- If a track's audio/analysis/artwork cannot be read, conversion continues and the track is imported with available metadata (counted as degraded).

## Troubleshooting

- **"no rekordbox export found"**: make sure `--drive` points to the drive root that contains `PIONEER/rekordbox/exportLibrary.db` or `PIONEER/rekordbox/export.pdb`.
- **"--pdb was specified but export.pdb was not found"**: remove `--pdb` to use OneLibrary, or export a Device Library to the drive.
- **Permission errors**: ensure the drive is mounted read/write and not locked by another app.
- **After conversion, eject safely** before unplugging the drive.

## License

MIT. This code is extracted/adapted from EngineX-OS. See [LICENSE](LICENSE).
