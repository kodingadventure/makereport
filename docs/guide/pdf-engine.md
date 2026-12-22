# PDF engine setup

This page answers one question: how do you install what goweasy needs to make a PDF, and how do you tell goweasy where it is?

goweasy does not draw PDFs itself. It hands the finished HTML to WeasyPrint. The program it runs is called the PDF engine, and it is one of two things:

- a Python interpreter that has WeasyPrint installed (goweasy runs `<path> -m weasyprint`), or
- the `weasyprint` command itself.

Either way you need WeasyPrint 70.0 or newer. With Python, you also need Python 3.10 or newer. The preview does not need any of this.

## Install

### macOS

With Homebrew:

```sh
brew install weasyprint
```

Or with Python 3.10 or newer:

```sh
python3 -m pip install "weasyprint>=70.0"
```

### Linux

Install the Pango libraries WeasyPrint needs, then WeasyPrint. On Debian or Ubuntu:

```sh
sudo apt-get install -y libpango-1.0-0 libpangoft2-1.0-0 libharfbuzz-subset0
python3 -m pip install "weasyprint>=70.0"
```

Other distributions name these packages differently; see the [WeasyPrint installation guide](https://doc.courtbouillon.org/weasyprint/stable/first_steps.html).

### Windows

Either install Python 3.10 or newer and run `python -m pip install "weasyprint>=70.0"`, or download the WeasyPrint executable from the [official WeasyPrint releases](https://github.com/Kozea/WeasyPrint/releases). The executable comes as a zip: unzip it and point goweasy at the unzipped `weasyprint.exe` (see below).

The Python installer for Windows usually gives you `python`, not `python3`. With a Python install, set `GOWEASY_PDF_ENGINE=python`.

goweasy's own tests do not cover the Windows executable. If it fails for you, check it from the command line first with `weasyprint --version`.

## Tell goweasy where it is

By default goweasy runs `python3`. To use another path, set the `GOWEASY_PDF_ENGINE` environment variable, or call `SetPDFEngine` (safe at any time, also while renders run):

```go
gw := goweasy.New()
gw.SetPDFEngine(`C:\tools\weasyprint\weasyprint.exe`)
```

## Check it

`CheckPDFEngine` runs the path and says what it found. An empty path checks the default.

```go
info, err := goweasy.CheckPDFEngine(ctx, `C:\tools\weasyprint\weasyprint.exe`)
if err != nil {
	log.Fatal(err) // a *goweasy.PDFEngineError; its Code says why
}
log.Printf("%s, WeasyPrint %s", info.Kind, info.WeasyPrintVersion)
```

`FindPDFEngines` looks on `PATH` and in common install locations and lists every engine it finds, ready ones first. It finds a Windows `weasyprint.exe` only when it is on `PATH`, because the executable has no fixed install location: elsewhere, give `SetPDFEngine` the path yourself.

If a render fails because of the engine, the API answers `503` with a code such as `pdf-engine-not-found`, and the designer shows a message for it. See [Errors](./rest-api.md#errors) for the codes, [PDF engine](./go-api.md#pdf-engine) for the Go API and [FAQ](./faq.md#download-pdf-fails-or-weasyprint-is-not-found).
