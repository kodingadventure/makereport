# Contributing

For anything larger than a small fix, open an issue first to agree on the
approach before you write the code.

## Setup

You need [moon](https://moonrepo.dev/docs/install) 2. It installs the Go, Node
and golangci-lint versions pinned in `.moon/toolchains.yml`, so don't install
those by hand.
The first run takes a minute or two.

```sh
moon run install
moon run install-fagus             # only for PDF output and PDF tests
```

If moon fails with `Failed to load plugin from ghcr.io/moonrepo/…`, set these
variables and run it again. moon's plugins
[moved to a new address](https://titon.dev/blog/titon-github-rename) that older
moon releases don't know:

```sh
export MOON_BUILTIN_REGISTRY_NAMESPACE=titon
export PROTO_BUILTIN_REGISTRY_NAMESPACE=titon
```

`install-fagus` supports macOS and glibc Linux (arm64 and x86_64). It puts
`fagus` in `~/.local/bin`, or in `FAGUS_INSTALL_DIR`; that folder must be on
your `PATH`. On other systems, see
[PDF engine setup](docs/guide/pdf-engine.md).

moon installs `golangci-lint` with `go install`, so the lint tasks also need
`$HOME/go/bin` on your `PATH`.

## Commands

Run everything through `moon run`, not bare `go` or `npm`. A task without a
project prefix runs in the `root` project, from any folder; tasks of the other
projects need theirs, such as `frontend:test`.

| Task                 | Command                                             |
| -------------------- | --------------------------------------------------- |
| Build                | `moon run build`                                    |
| Test                 | `moon run test` + `moon run frontend:test`          |
| Lint                 | `moon run lint` + `moon run frontend:lint`          |
| Format               | `moon run format` + `moon run frontend:format`      |
| Rebuild the widget   | `moon run frontend:build-widget`                    |
| Check the user guide | `moon run check-guide`                              |
| Designer dev server  | `moon run dev`                                      |
| Seed the example app | `moon run example:seed`                             |
| Browser test         | `moon run example-e2e:test`                         |

Before you push, run the checks for the code you touched. CI also lints and
tests `example/`, checks formatting, and runs `go vet` for Windows; the tasks are
listed in [`docs/agents/verify.md`](docs/agents/verify.md).

`moon run example:reset` deletes the example app's database and generated files
in `example/data/`, including the reports you created, and seeds it again.
Images you uploaded stay in `example/assets/`.

The browser test needs Fagus and downloads Chromium on its first run. It
uses its own data dir (`example/e2e/.data/`) and ports `18080` and `15174`, so
it never touches `example/data/`. Its uploads do go to `example/assets/`. It is not part of `moon ci`; CI runs it as a
separate step.

PDF tests skip when Fagus is missing. CI sets
`MAKEREPORT_REQUIRE_PDF_ENGINE=1`, which turns that skip into a failure.

## Running the example app

`example/` is a separate Go module (`github.com/kodingadventure/makereport/example`)
with a realistic invoicing app built on makereport: seeded templates and data
sources in `example/showcase/`, and a React front end in `example/frontend/`.

```sh
moon run install           # Go and frontend dependencies
moon run example:dev       # the example app (Vite on :5174, Go API on :8080)
moon run example:seed      # sample companies, invoices, and payments (the app starts empty)
moon run dev               # the designer dev server (:5173) against the example backend
```

PDF output needs Fagus (`moon run install-fagus`). The example runs `fagus`
unless `MAKEREPORT_PDF_ENGINE` names another path (see `example/.env.example`).

## User guide

The user guide is in [`docs/guide/`](docs/guide/README.md), written as plain
Markdown that renders the same on GitHub and Jekyll. Screenshots and the README's
animation are regenerated with `moon run example-e2e:screenshots` when the
designer UI changes; commit the updated files in `docs/guide/assets/`. This task
is not run in CI.

GitHub Pages publishes the guide with Jekyll, so two rules apply:

- A page that contains `{{` or `{%` starts with `<!-- {% raw %} -->` after its
  title and ends with `<!-- {% endraw %} -->`.
- Links that leave `docs/guide/` are absolute GitHub URLs.

Two files help coding agents use makereport: `docs/guide/llms.txt` lists every
guide page, and [`skills/makereport/SKILL.md`](skills/makereport/SKILL.md) is the
skill that people install in their own projects. Add a new page to `llms.txt`.
Update the skill when installing, mounting or a limit it names changes.

`moon run check-guide` checks the two rules above, that `llms.txt` lists every
page, and that both files name only pages that exist.

## Branches and pull requests

`main` changes only through pull requests.

- Make each pull request one complete outcome: something one sentence describes
  and one revert undoes. Keep follow-up fixes on the same branch, and include
  small related fixes instead of opening a pull request for each.
- Name the branch `<type>/<slug>`, for example `fix/footer-page-break`.
- Write the pull request title as a Conventional Commits message: pull requests
  are squash-merged, and the title becomes the commit on `main`. List each part
  in the body when there are several.
- Put `Fixes #<number>` in the pull request body to close the issue on merge.
- The `ci` check must be green before the merge. Vulncheck runs separately and
  does not block it.
- The branch is deleted after the merge.
- There is no `dev` branch. Versions are git tags (`vX.Y.Z`) only.

## Releases

A release is a `vX.Y.Z` tag on a commit of `main` whose `ci` run is green. There
are no changesets and no version file: `go get` with `@latest` picks up the
newest stable tag.

```sh
moon run release                # interactive
moon run release -- --dry-run   # preview, creates nothing
```

You need the [GitHub CLI](https://cli.github.com) signed in, and a clean `main`
that matches `origin/main`. If `ci` is still running on that commit, the task
offers to wait for it. It then shows a version menu and the release notes,
previews the result and asks for confirmation before it creates the annotated
tag, pushes it and publishes the GitHub Release. A real release needs an
interactive terminal.

`--version vX.Y.Z[-pre]` skips the version menu, for example
`moon run release -- --dry-run --version v0.3.0`.

A published tag can never be reused, because the Go checksum database remembers
its content. To try a change in a consumer before releasing it, run
`go get github.com/kodingadventure/makereport@main`, or publish a `vX.Y.Z-rc.N`
candidate (`@latest` prefers stable releases over it).

### Release notes

The notes are written by hand in [`CHANGELOG.md`](CHANGELOG.md). When a change
is worth telling users about, add it under `## Unreleased` in the same pull
request, with `### Breaking changes` and `### Migration` sections when something
breaks.

Before a release, a pull request moves those entries under a new `## vX.Y.Z`
heading and leaves `## Unreleased` empty above it. The release task publishes
that section above the list of pull requests that GitHub generates (the first
release has the section only), and refuses to run without it. A candidate such
as `vX.Y.Z-rc.1` uses the section of `vX.Y.Z`; add what changes after a
candidate to that section until the stable version is out.

## Before you open a pull request

- **Rebuild the widget if you changed `frontend/`.** `frontend/build/widget.js`
  is committed so `go get` works without Node. CI fails if it doesn't match the
  source.
- **Keep the embed contract in sync.** `example/frontend/src/embed/` must stay
  identical to `frontend/embed/`: run `moon run example:sync-designer-types`.
- **Add tests** for behavior you change. Lint, formatting, and tests must pass.

## Project layout

```
*.go (repo root)     Public package makereport — Engine struct, domain model
                     types (defined here), Storage/DataSource/PDFGenerator interfaces,
                     the net/http Handler, go:embed frontend serving, schema
                     inference.
fiberadapter/        Fiber v3 adapter (fiberadapter.RegisterRoutes).
datasource/          Generic DataSource adapter (datasource.New).
testdata/            Fixtures shared by the tests.
internal/renderer/   Shared CSS and document-wrapper pipeline (BuildFullCSS,
                     WrapHTMLDocument) for raw-mode rendering.
internal/handlebars/ Built-in raymond helpers for raw-mode templates.
internal/pdf/        Fagus PDF generator: engine detection, and the Go
                     resource inliner that enforces the Fetch Policy.
frontend/            React 19 + Mantine + Vite designer UI. The built bundle
                     frontend/build/widget.js is committed and embedded at
                     compile time. frontend/embed/ holds the
                     <MakeReportDesigner/> copy-paste contract, go:embedded for
                     cmd/makereport-sync.
cmd/makereport-sync/ CLI consumer apps `go run` to sync the embed contract
                     into their own source tree (see
                     docs/guide/embedding.md).
example/             Separate Go module: the example app (showcase/ holds the
                     seeded templates and data sources, frontend/ the React
                     app). example_test.go at the root holds the godoc examples.
tests/               Renderer unit + integration tests (PDF tests skip when
                     Fagus isn't installed; CI makes that a failure).
scripts/             Maintenance scripts; install-fagus.sh pins the Fagus
                     version CI uses.
skills/makereport/   Agent skill for people who use makereport in their own app.
docs/                ADRs, the user guide and agent docs.
```

## Conventions

Coding conventions for Go and TypeScript are in
[`.claude/skills/check-style/SKILL.md`](.claude/skills/check-style/SKILL.md).
Frontend files use kebab-case. Code, comments, docs, and commit messages are in
English.

Except for `check-style`, which is written here, the agent skills in
`.claude/skills/` are installed from public sources and pinned in
`skills-lock.json`; their licenses are in [`NOTICE`](NOTICE) and the
reasoning is in
[ADR 0011](docs/adr/0011-track-agent-skills-from-public-sources.md). Do not edit
them in place: change them upstream.

Commit messages follow
[Conventional Commits](https://www.conventionalcommits.org/), for example
`fix(pdf): keep the footer on every page`.

Domain terms are defined in [`GLOSSARY.md`](GLOSSARY.md). A decision that is
hard to reverse and came from a real trade-off gets an ADR in
[`docs/adr/`](docs/adr/).

## Security issues

Don't open a public issue. See [`SECURITY.md`](SECURITY.md).

## License

By contributing, you agree that your contributions are licensed under the
[MIT License](LICENSE).
