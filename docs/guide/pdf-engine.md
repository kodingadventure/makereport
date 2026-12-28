# PDF engine setup

This page answers one question: how do you install what makereport needs to make a PDF, and how do you tell makereport where it is?

makereport does not draw PDFs itself. It hands the finished HTML to [Fagus](https://github.com/nforst/fagus), a single program that turns HTML and CSS into PDF. That program is called the PDF engine. makereport needs Fagus 1.5 or newer, and you either install it yourself or [carry it in your application](#carry-fagus-in-your-application). The preview does not need it.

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

## Carry Fagus in your application

Use this when the people who run your application should not have to know about a PDF engine. The [fagusbin](https://github.com/kodingadventure/fagusbin) Go module holds the Fagus program and gives you its path. It is optional, and it is unofficial: the Fagus project does not make or endorse it.

```sh
go get github.com/kodingadventure/fagusbin
```

```go
engine := makereport.New()
if os.Getenv("MAKEREPORT_PDF_ENGINE") == "" { // let an operator choose another Fagus
	path, err := fagusbin.Path()
	if err != nil {
		log.Fatal(err)
	}
	engine.SetPDFEngine(path)
}
```

`SetPDFEngine` wins over `MAKEREPORT_PDF_ENGINE`, so the code checks the variable first.

- It carries Fagus for Linux (amd64 and arm64), macOS (Intel and Apple silicon) and Windows (amd64). On other platforms your application still builds, and `Path` returns an error.
- Its Linux programs are the musl builds. They are linked statically, so they run on glibc systems too, but makereport's own tests use the glibc build.
- Your application grows by about 13 MB.
- `Path` unpacks the program into your user cache folder. That folder must be writable and must allow programs to run. In a container, or anywhere it does not, use `fagusbin.PathIn(dir)` with a folder that does, such as a `/tmp` mounted with `exec`. Only the user that runs your application should be able to write to it.
- It has not been tested with antivirus software on Windows.

### License files

Fagus is under the MIT license or the Apache License 2.0. When your application carries the program, with `fagusbin` or in its installer, the simplest way to comply is to include [`LICENSE-MIT`](https://github.com/nforst/fagus/blob/v1.5.1/LICENSE-MIT), [`LICENSE-APACHE`](https://github.com/nforst/fagus/blob/v1.5.1/LICENSE-APACHE) and the `THIRD-PARTY-NOTICES` file of the release. `fagusbin` has a copy of all three in [`third_party/fagus`](https://github.com/kodingadventure/fagusbin/tree/main/third_party/fagus).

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

`FindPDFEngines` looks on `PATH` and in common install locations and lists the engines it finds, ready ones first. It leaves out a file that the system does not allow to run, and it does not read `MAKEREPORT_PDF_ENGINE`; use `CheckPDFEngine` for those. On Windows it looks on `PATH` only: elsewhere, give `SetPDFEngine` the path yourself.

If a render fails because of the PDF engine, the API answers `503` with a code such as `pdf-engine-not-found`, and the designer shows a message for it. See [Errors](./rest-api.md#errors) for the codes, [PDF engine](./go-api.md#pdf-engine) for the Go API and [FAQ](./faq.md#download-pdf-fails-or-fagus-is-not-found).
