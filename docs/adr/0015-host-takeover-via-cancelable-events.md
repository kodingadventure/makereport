# Hosts take over Back and Download PDF through cancelable events

Embedding hosts need to own two actions inside the designer: leaving the editor, and saving the rendered PDF. The built-in behaviour (jump to the internal template list, `<a download>`) is wrong for some hosts: they have their own navigation, and desktop webviews such as WKWebView silently ignore `<a download>`.

We decided that Back dispatches a cancelable `makereport:close` CustomEvent and Download PDF dispatches a cancelable `makereport:download-pdf` CustomEvent (`detail: { blob, filename }`) on the `<makereport-designer>` element. A host takes over by calling `preventDefault()` in a listener; the widget then skips its built-in behaviour. Without a listener that cancels the event, the built-in behaviour runs, so existing embeds are unchanged. The `<MakeReportDesigner/>` wrapper calls `preventDefault()` itself when `onClose` or `onDownloadPdf` is given.

## Considered Options

- **Only hide the buttons** (`backButton={false}`, `downloadPdfButton={false}`): rejected. The host would not know when the user leaves, and a desktop webview could not save the PDF at all.
- **`onClose` as a notification, then still go to the internal list**: rejected. The internal list has a delete button for templates the host may treat as mandatory.

## Consequences

The two events are part of the Custom Element contract, next to `makereport:save`, and live in `makereport-designer-elements.d.ts`. The `backButton` and `downloadPdfButton` props stay as the way to hide or restyle the buttons.
