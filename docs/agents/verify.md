# Verify Gates

Run only the stacks a change touches. Always through `moon run`.

## Go (`*.go`, `go.mod`)

- `moon run format-check` — gofmt clean (fix with `moon run format`)
- `moon run lint` — golangci-lint (depends on `frontend:build-widget`)
- `moon run test` — `go test -race -cover`; PDF tests skip when Fagus is missing
- `moon run vet-windows` — `go vet` of `internal/pdf` for `GOOS=windows`

## Frontend (`frontend/**` `.ts .tsx .js .jsx .css`)

- `moon run frontend:format-check` — prettier (fix with `moon run frontend:format`)
- `moon run frontend:lint` — tsc + oxlint
- `moon run frontend:test`

## Example app (`example/**`)

- `moon run example:lint` — golangci-lint (also runs `example-frontend:lint`)
- `moon run example:test` — `go test -race -cover`
- `moon run example-frontend:format-check` — prettier for `example/frontend`
- `moon run example-e2e:lint`
- `moon run example-e2e:format-check`

## Browser test (not a gate)

`moon run example-e2e:test` — Playwright against the example app. Run it when the change touches the widget/embed, the `example/` UI, or the PDF/preview path. It is not part of `moon ci`.

`moon run example-e2e:screenshots` — regenerates the guide screenshots and the README GIF in `docs/guide/assets/`. Run it when the designer UI changes; not a gate, not in CI.

## Tool versions

Node, Go and golangci-lint versions are pinned in `.moon/toolchains.yml`; moon installs them. Do not install or bump them by hand. The minimum Go version for library users is set by `go.mod`.

## Docs only

- `moon run check-guide` — when `docs/guide/` or `skills/makereport/` changes (links that leave the guide, Jekyll `raw` wrapping, pages missing from `llms.txt`, page names that do not exist)

No other gate. Check links and code samples by reading.
