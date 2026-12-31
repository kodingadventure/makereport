# FAQ

## Download PDF fails, or Fagus is not found

makereport makes PDFs with the Fagus program: `fagus` on `PATH` unless the `MAKEREPORT_PDF_ENGINE` environment variable or `SetPDFEngine` names another. The designer shows why it cannot run: not found, not allowed to run, not Fagus, too old, or failed while rendering. A program in a folder mounted with `noexec` is not allowed to run, so move it to a folder that allows programs. Install Fagus 1.5 or newer and point makereport at it. See [PDF engine setup](./pdf-engine.md) and [Requirements](https://github.com/kodingadventure/makereport/blob/main/README.md#requirements). The preview does not need Fagus, so it keeps working.

## Content or a table border is cut off at the right edge of the PDF

The PDF cuts off whatever reaches outside the page's printable area. The usual cause is an element with `width: 100%` and a left margin, which is then wider than the page by that margin. Reduce the width by the same amount, for example `margin-left: 12pt; width: calc(100% - 12pt);`.

makereport also keeps 1px free on the right of `body` in print, so that the right border of a full-width table is not thinned. If your CSS sets `padding` on `body`, it replaces that pixel.

## My report is gone after a restart

The default storage keeps reports in memory. Give makereport your own storage with `SetStorage`. See [Programmatic usage](./go-api.md#programmatic-usage) and [Extension points](./go-api.md#extension-points).

## An image is blocked, or missing from the PDF

A URL on another website is blocked in both the preview and the PDF until you allow its host with `SetAllowedHosts`. The preview lists the blocked URLs. See [Security](./security.md#outside-urls-are-blocked). If an allowed image shows in the preview but not in the PDF, check the notes under [Remote images and fonts](./security.md#remote-images-and-fonts): the PDF does not follow redirects, skips a source over its limits and uses `src`, not `srcset`.

## The designer does not load under a path

Mount the handler at the base path and do not wrap it in `http.StripPrefix`. Call `SetBasePath` before `Handler()`. See [Mounting under a non-root path](./mounting.md#mounting-under-a-non-root-path).

## Fiber or net/http?

Either. The root package uses only `net/http`. Fiber v3 is supported through `fiberadapter`, which is the only package that imports Fiber. chi, Gin and Echo work through `Handler()`. See [Quick start](./quick-start.md#use-fiber-instead-of-nethttp) and [Mounting on your server](./mounting.md).

## Can I put the designer inside my React app?

Yes. makereport serves the designer as a custom element, which you can wrap in a small React component. See [Embedding the designer as a React component](./embedding.md).

## How does the browser send my auth token?

The designer widget can forward your app's token on each request. See [Forwarding your app's auth to the widget](./embedding.md#forwarding-your-apps-auth-to-the-widget).

## A request is rejected as too large

The limit is 4 MiB. Raise it with `SetMaxBodySize` (bytes) before `Handler()`. With Fiber, raise `fiber.Config.BodyLimit` too. See [Request body limit](./mounting.md#request-body-limit).

## My tables have borders I did not add

makereport adds built-in styles to every document, including borders and bold headers on tables. Turn them off with the `Built-in styles` switch in the designer's page settings. See [Built-in styles](./templates-reference.md#built-in-styles) and [Templates & Handlebars](./templates.md#a-table).

## The designer preview needs a parameter such as invoiceId

Open the report in the editor and enter the value under [Sample parameters](./designer-tour.md#sample-parameters) in `Report Settings`. If the data source declares the parameter with `datasource.WithParams`, its row is already there. The designer sends the value to `Fetch`; your app still sends its own parameters when it prints. The new report form has no such box, so also make `Fetch` return sample data when the parameter is empty. See [Data flow](./templates-reference.md#data-flow).

## Can I put makereport in front of another handler?

Yes. `Handler()` matches the full request path, so a small middleware can send the base path to it and everything else to the next handler. See [As middleware in front of another handler](./mounting.md#as-middleware-in-front-of-another-handler).
