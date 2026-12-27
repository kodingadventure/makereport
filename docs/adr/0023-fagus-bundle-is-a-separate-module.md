# The Fagus program is bundled by a separate, optional module

With [ADR 0021](./0021-fagus-is-the-built-in-pdf-engine.md), every machine needs the Fagus program installed. The end users of an application built on makereport are often not technical, and should not have to set up a PDF engine. Developers and technical users who already have Fagus should not pay for that.

We decided that a separate Go module, [`fagusbin`](https://github.com/kodingadventure/fagusbin), in its own repository, carries the program. One module holds it for five platforms, and an application carries only the program of the platform it is built for. The module only gives a path, which the application passes to `SetPDFEngine`: it does not import makereport, makereport does not import it, and it reads no environment variable, so other Go projects can use it too. Its version numbers are its own, starting at v0.1.0, so that a fix to the module does not wait for a Fagus release.

## Considered Options

- **Fagus inside makereport**: rejected. Every application would grow, and bundling would not be optional.
- **One module per platform, plus a main one**: rejected. It only makes the download for `go build` smaller, but every release would need six modules with matching versions.
- **An install command as the main answer**: rejected. The end user would still have a step to do.
- **The names `go-fagusbin` and `go-fagus-embed`**: rejected. The first gives a module path that differs from the package name, the second reads as if the engine runs inside the application.
- **The developer puts Fagus in the application's installer**: kept as the fallback for those who do not want the module.

## Consequences

- A new Fagus release reaches these applications only after a `fagusbin` release.
- The program is written to disk before it runs, so it needs a folder that is writable and allows programs to run.
- An application that carries the program must include the Fagus license files.
