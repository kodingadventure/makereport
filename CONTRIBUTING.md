# Contributing

For anything larger than a small fix, open an issue first so the approach can
be agreed before you write the code.

## Setup

You need [moon](https://moonrepo.dev/docs/install). It downloads the Go and
Node versions pinned in `.moon/toolchains.yml`, so don't install those by hand.
The first run takes a minute or two.

```sh
moon run root:install
moon run root:install-weasyprint   # needs python3; only for PDF output and PDF tests
```

WeasyPrint also needs Pango; see its
[installation guide](https://doc.courtbouillon.org/weasyprint/stable/first_steps.html).

## Commands

Run everything through `moon run`, not bare `go` or `npm`.

| Task                 | Command                                             |
| -------------------- | --------------------------------------------------- |
| Build                | `moon run root:build`                               |
| Test                 | `moon run root:test` + `moon run frontend:test`     |
| Lint                 | `moon run root:lint` + `moon run frontend:lint`     |
| Format               | `moon run root:format` + `moon run frontend:format` |
| Rebuild the widget   | `moon run frontend:build-widget`                    |
| Designer dev server  | `moon run root:dev`                                 |
| Seed the example app | `moon run example:seed`                             |
| Browser test         | `moon run example-e2e:test`                         |

`moon run example:reset` wipes `example/data/`, including whatever you created
in the example app.

The browser test needs WeasyPrint and downloads Chromium on its first run. It
uses its own data dir (`example/e2e/.data/`) and ports `18080` and `15174`, so
it never touches `example/data/`. It is not part of `moon ci`; CI runs it as a
separate step.

PDF tests skip when WeasyPrint is missing. CI sets
`GOWEASY_REQUIRE_WEASYPRINT=1`, which turns that skip into a failure.

## User guide

The user guide is in [`docs/guide/`](docs/guide/README.md), written as plain
Markdown that renders the same on GitHub and Jekyll. Screenshots are regenerated
with `moon run example-e2e:screenshots` when the designer UI changes; commit the
updated PNGs in `docs/guide/assets/`. This task is not run in CI.

## Branches and pull requests

`main` changes only through pull requests.

- Use one branch per change, named `<type>/<slug>`, for example
  `fix/footer-page-break`.
- Write the pull request title as a Conventional Commits message: pull requests
  are squash-merged, and the title becomes the commit on `main`.
- Put `Fixes #<number>` in the pull request body to close the issue on merge.
- The `ci` check must be green before the merge. Vulncheck runs separately and
  does not block it.
- The branch is deleted after the merge.
- There is no `dev` branch. Versions are git tags (`vX.Y.Z`) only.

## Before you open a pull request

- **Rebuild the widget if you changed `frontend/`.** `frontend/build/widget.js`
  is committed so `go get` works without Node. CI fails if it doesn't match the
  source.
- **Keep the embed contract in sync.** `example/frontend/src/embed/` must stay
  identical to `frontend/embed/`: run `moon run example:sync-designer-types`.
- **Add tests** for behavior you change. Lint, formatting, and tests must pass.

## Conventions

Coding conventions for Go and TypeScript are in
[`.claude/skills/check-style/SKILL.md`](.claude/skills/check-style/SKILL.md).
Frontend files use kebab-case. Code, comments, docs, and commit messages are in
English.

The agent skills in `.claude/skills/` are installed from public sources and
pinned in `skills-lock.json`; their licenses are in [`NOTICE`](NOTICE) and the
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
