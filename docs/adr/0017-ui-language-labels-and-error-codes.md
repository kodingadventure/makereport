# One label catalog in the frontend; the server sends stable error codes

Embedding hosts need the designer in their users' language, and the host's language can change while the designer is open (a Settings page, for example). Texts reach the screen from two places: the React components and the REST API's error messages.

We decided that the frontend holds the only text catalog. The embed takes `locale` (a BCP 47 tag) and `labels` (`Partial<MakeReportLabels>`). The widget ships the dictionaries `en` (default) and `id`; any other language comes from the host through `labels`. A text resolves in this order: a button's own `children`, then `labels`, then the `locale` dictionary, then English. Keys are flat `<area>.<name>` strings with `{name}` placeholders. The English dictionary and the `MakeReportLabels` type live in `makereport-designer-labels.ts`, a contract file `makereport-sync embed-types` copies into the consumer, so a host that writes a full dictionary gets a compile error for a missing key. `locale` and `labels` update in place, without remounting the editor.

The Go server has no catalog and does not translate. Every error body keeps its English `error` text and gains a stable `code` and, when the text has variables, `params` (see ADR 0007 for which errors may reach the browser). The designer translates a known `code` through the key `error.<code>`; a code it does not know is shown through the `error` text as-is. Errors a consumer wraps with `PublicError` carry no `code`, except in the data source test, where the failed step has one.

## Considered Options

- **A catalog in the Go server**: rejected. The consumer would configure two places, the server does not know the host's locale, and a consumer's own `PublicError` text could not be translated.
- **An i18n library**: rejected. It adds to the `widget.js` bundle for plain key lookup and `{name}` substitution.

## Consequences

Label keys and error codes are part of the public contract: they may be added, never renamed or removed. A key added later falls back to English until the host translates it. Template content, the Preview and the PDF are not translated. The CodeMirror search panel and the autocomplete section names and descriptions stay English.
