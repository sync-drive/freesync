<p align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="assets/logos/freesync-logo-white-on-dark.png">
        <img src="assets/logos/freesync-logo-black-on-white.png" alt="FreeSync" width="120">
      </picture>
    </p>

# FreeSync

FreeSync turns storage you already control into a drive you can open in Finder, Windows File Explorer, or a Linux file manager. It fetches files on demand. You can also browse your storage in the web dashboard or self-host shared drives for your team.

- Connect Amazon S3, S3-compatible storage such as Cloudflare R2, Azure Blob Storage, SFTP, or Cloudinary.
- Edit files on writable S3, Azure Blob, and managed mounts. FreeSync stages changes locally and uploads them in the background.
- Share managed drives with read or write access, optional file history, and server backups.

[Installation](#installation) · [First run](#first-run) · [Contributing](#contributing)

## Screenshots

**Dashboard** · Browsing a Cloudflare R2 connection in the Files view.

![FreeSync dashboard showing folders and files in a Cloudflare S3 connection](assets/docs/dashboard.png)

**macOS Finder** · Browsing the mounted FreeSync volume.

![The FreeSync volume open in macOS Finder](assets/docs/finder.png)

## Installation

Clone the repository and run the commands for your platform from the checkout. Dashboard builds require Node.js 22.12 or later with npm. FreeSync requires Go 1.27.4 or later.

```sh
git clone https://github.com/devchux/freesync.git
cd freesync
```

### macOS

Install Homebrew and the Xcode Command Line Tools (`xcode-select --install`), then run:

```sh
make deps-macos
make install-macos
```

The dependency target installs Go and macFUSE if needed. Complete any macFUSE system approval or restart before mounting. [macFUSE setup](https://github.com/macfuse/macfuse/wiki/Getting-Started)

### Linux

Install Go, Make, a C compiler, pkg-config, and FUSE 3 with its development headers. On Debian or Ubuntu, the system packages are `make gcc pkg-config fuse3 libfuse3-dev`.

```sh
make install-linux
```

On macOS and Linux, add `~/.local/bin` to your PATH or run the binary directly from that directory. Use `make install` for a dashboard build without native mounting.

### Windows

Install Go and WinFsp, then build in PowerShell. [WinFsp releases](https://winfsp.dev/rel/)

```powershell
npm --prefix web ci
npm --prefix web run build
$env:CGO_ENABLED = "0"
go build -tags winfsp,dashboard -o freesync.exe ./cmd/freesync
```

## First run

Start the dashboard with `freesync ui`, open `http://127.0.0.1:8385`, and add a connection under **Storage**. To connect and mount from the terminal, run:

```sh
freesync drive setup
freesync drive mount
```

In PowerShell, use `.\freesync.exe` in place of `freesync`. Open `~/FreeSync` on macOS or Linux, or the drive letter printed on Windows. Press **Ctrl+C** to unmount.

To remove the CLI’s saved direct storage connection, unmount the drive and run `freesync drive disconnect`. In the dashboard, open the connection’s actions under **Storage** and choose **Disconnect**.

Run `freesync --help` or `freesync drive --help` to see the available commands.

## Contributing

Follow the [installation steps](#installation) to build FreeSync from source. Before opening a pull request, run `go test ./...` for Go changes or `npm --prefix web run build` for dashboard changes after installing the web dependencies. For native mount changes, include the platform you tested on.

When [reporting a bug](https://github.com/devchux/freesync/issues/new), include your OS, storage backend, steps to reproduce, and whether the issue occurs in the dashboard or on a mounted drive.
