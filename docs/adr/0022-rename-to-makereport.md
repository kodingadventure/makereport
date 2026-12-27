# The project is renamed to makereport

The name goweasy pointed at WeasyPrint, which is no longer used ([ADR 0021](./0021-fagus-is-the-built-in-pdf-engine.md)). We decided to call the project makereport, a name that points at no PDF engine.

We rename now because nothing has been released at a `github.com/kodingadventure` path yet, so users move only once. The main type is `makereport.Engine`. It is not the PDF engine, which is the `fagus` program. There are no aliases for the old names.

## Considered Options

- **`reportkit`**: rejected, several projects already use it.
- **`reportloom`**: rejected, its .com is an existing site.
- **`go-pdf-kit` or `go-pdf-builder`**: rejected, they read as PDF drawing libraries.

## Consequences

- The module path, the main type, the custom element, its events, the environment variables and the `makereport-sync` command change.
- `github.com/budiadiono/goweasy` stays frozen ([ADR 0014](./0014-repository-under-kodingadventure.md)).
