# PDF engine setup

This page answers one question: how do you install what makereport needs to make a PDF, and how do you tell makereport where it is?

makereport does not draw PDFs itself. It hands the finished HTML to [Fagus](https://github.com/nforst/fagus), a single program that turns HTML and CSS into PDF. That program is called the PDF engine. makereport needs Fagus 1.5 or newer, and you install it yourself. The preview does not need it.

## Install

Download the program for your system from the [Fagus releases page](https://github.com/nforst/fagus/releases), compare its SHA-256 with the `SHA256SUMS` file of the same release, rename it to `fagus` (`fagus.exe` on Windows) and put it in a folder on `PATH`. The commands below use version 1.5.1.

| System                      | File                                |
| --------------------------- | ----------------------------------- |
| macOS, Apple silicon        | `fagus-aarch64-apple-darwin`        |
| macOS, Intel                | `fagus-x86_64-apple-darwin`         |
| Linux x86_64, glibc         | `fagus-x86_64-unknown-linux-gnu`    |
| Linux arm64, glibc          | `fagus-aarch64-unknown-linux-gnu`   |
| Linux x86_64, musl (Alpine) | `fagus-x86_64-unknown-linux-musl`   |
| Linux arm64, musl (Alpine)  | `fagus-aarch64-unknown-linux-musl`  |
| Windows x64                 | `fagus-x86_64-pc-windows-msvc.exe`  |

makereport's own tests do not cover Windows or musl. If Fagus fails for you there, check it from the command line first with `fagus --version`.

### macOS

Set `asset` to the file for your Mac:

```sh
asset=fagus-aarch64-apple-darwin
base=https://github.com/nforst/fagus/releases/download/v1.5.1
curl -fLO "$base/$asset"
curl -fLO "$base/SHA256SUMS"
grep " $asset\$" SHA256SUMS | shasum -a 256 -c -
sudo mkdir -p /usr/local/bin
sudo install -m 755 "$asset" /usr/local/bin/fagus
```

Go on only if the check prints `OK`.

### Linux

Set `asset` to the file for your system. On Alpine and other musl systems, pick a `musl` file.

```sh
asset=fagus-x86_64-unknown-linux-gnu
base=https://github.com/nforst/fagus/releases/download/v1.5.1
curl -fLO "$base/$asset"
curl -fLO "$base/SHA256SUMS"
grep " $asset\$" SHA256SUMS | sha256sum -c -
sudo install -m 755 "$asset" /usr/local/bin/fagus
```

Go on only if the check prints `OK`. As `root`, leave out `sudo`.

### Windows

In PowerShell:

```powershell
$asset = "fagus-x86_64-pc-windows-msvc.exe"
$base = "https://github.com/nforst/fagus/releases/download/v1.5.1"
Invoke-WebRequest "$base/$asset" -OutFile fagus.exe
Invoke-WebRequest "$base/SHA256SUMS" -OutFile SHA256SUMS
(Get-FileHash fagus.exe -Algorithm SHA256).Hash
Select-String $asset SHA256SUMS
```

The two hashes must match; upper and lower case do not matter. Then move `fagus.exe` to a folder on `PATH`.

### Shipping Fagus with your application

Fagus is under the MIT license or the Apache License 2.0. An application that carries the program must include [`LICENSE-MIT`](https://github.com/nforst/fagus/blob/v1.5.1/LICENSE-MIT), [`LICENSE-APACHE`](https://github.com/nforst/fagus/blob/v1.5.1/LICENSE-APACHE) and the `THIRD-PARTY-NOTICES` file of the release.

## Tell makereport where it is

By default makereport runs `fagus` from `PATH`. To use another path, set the `MAKEREPORT_PDF_ENGINE` environment variable, or call `SetPDFEngine` (safe at any time, also while renders run):

```go
engine := makereport.New()
engine.SetPDFEngine("/opt/fagus/fagus")
```

Fagus also uses the fonts installed on the machine, so text in a font you did not register with makereport can look different from one server to another. See [Fonts & images](./fonts-and-images.md) to register your own.

## Check it

`CheckPDFEngine` runs the path and says what it found. An empty path checks the default.

```go
info, err := makereport.CheckPDFEngine(ctx, "/opt/fagus/fagus")
if err != nil {
	log.Fatal(err) // a *makereport.PDFEngineError; its Code says why
}
log.Printf("%s %s", info.Kind, info.Version)
```

`FindPDFEngines` looks on `PATH` and in common install locations and lists every engine it finds, ready ones first. On Windows it looks on `PATH` only: elsewhere, give `SetPDFEngine` the path yourself.

If a render fails because of the PDF engine, the API answers `503` with a code such as `pdf-engine-not-found`, and the designer shows a message for it. See [Errors](./rest-api.md#errors) for the codes, [PDF engine](./go-api.md#pdf-engine) for the Go API and [FAQ](./faq.md#download-pdf-fails-or-fagus-is-not-found).
