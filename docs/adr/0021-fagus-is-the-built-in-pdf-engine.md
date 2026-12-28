# Fagus is the only built-in PDF engine

> Bundling is answered by [ADR 0023](./0023-fagus-bundle-is-a-separate-module.md): the optional `fagusbin` module carries the program. makereport itself still does not download or bundle it.

The built-in generator ran WeasyPrint in a new Python process for every PDF. That was slow and used a lot of memory on long tables, and every host had to install WeasyPrint, normally with Python. [Fagus](https://github.com/nforst/fagus), a single program that turns HTML and CSS into PDF, did the same work with far less CPU and memory.

We decided that Fagus replaces WeasyPrint as the one built-in engine. makereport starts one `fagus worker` process per document. The rules of [ADR 0006](./0006-url-fetch-policy.md) and the Go inlining of [ADR 0018](./0018-fetch-policy-enforced-in-go.md) stay.

## Considered Options

- **Keep WeasyPrint as a second choice**: rejected. It means two engines to maintain, and the slower one gains a host little.
- **A long-lived Fagus process**: rejected. It keeps memory between documents (on macOS much more than on Linux), and `Engine` would need a `Close()`.
- **Download or bundle the program**: rejected for now. It can be added later without breaking hosts.

## Consequences

- A host installs the Fagus program itself.
- Fagus is a young project with in practice one developer. That is one reason the `PDFGenerator` interface stays: a host can plug in another engine.
- Content outside the page's printable area is cut off, as in Chrome.
- The error codes and label keys about Python and WeasyPrint are gone, and the codes no longer name an engine (`too-old`). [ADR 0017](./0017-ui-language-labels-and-error-codes.md) forbids removing them, but no release had carried them yet; from the first release on, its rule holds.
- The last code that runs WeasyPrint is at the git tag `last-weasyprint`.
