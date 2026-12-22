# FAQ

This page answers one question: what do you do when something does not work?

## Download PDF fails, or WeasyPrint is not found

goweasy runs WeasyPrint through a PDF engine: `python3` unless the `GOWEASY_PDF_ENGINE` environment variable or `SetPDFEngine` names another path. The designer shows why the engine cannot run, such as not found, Python or WeasyPrint too old, or WeasyPrint missing. Install Python 3.10 or newer with WeasyPrint 70.0 or newer, or the `weasyprint` command, and point goweasy at it. See [PDF engine setup](./pdf-engine.md) and [Requirements](https://github.com/kodingadventure/goweasy/blob/main/README.md#requirements). The preview does not need WeasyPrint, so it keeps working.

## My report is gone after a restart

The default storage keeps reports in memory. Give goweasy your own storage with `SetStorage`. See [Programmatic usage](./go-api.md#programmatic-usage) and [Extension points](./go-api.md#extension-points).

## An image is blocked, or missing from the PDF

A URL on another website is blocked in both the preview and the PDF until you allow its host with `SetAllowedHosts`. The preview lists the blocked URLs. See [Security](./security.md#outside-urls-are-blocked). If an allowed image shows in the preview but not in the PDF, check the notes under [Remote images and fonts](./security.md#remote-images-and-fonts): the PDF does not follow redirects, skips a source over its limits and does not load `srcset`.

## The designer does not load under a path

Mount the handler at the base path and do not wrap it in `http.StripPrefix`. Call `SetBasePath` before `Handler()`. See [Mounting under a non-root path](./mounting.md#mounting-under-a-non-root-path).

## Fiber or net/http?

Either. The root package uses only `net/http`. Fiber v3 is supported through `fiberadapter`, which is the only package that imports Fiber. chi, Gin and Echo work through `Handler()`. See [Quick start](./quick-start.md#use-fiber-instead-of-nethttp) and [Mounting on your server](./mounting.md).

## Can I put the designer inside my React app?

Yes. goweasy serves the designer as a custom element, and the guide shows a small React wrapper. See [Embedding the designer as a React component](./embedding.md).

## How does the browser send my auth token?

The designer widget can forward your app's token on each request. See [Forwarding your app's auth to the widget](./embedding.md#forwarding-your-apps-auth-to-the-widget).

## A request is rejected as too large

The limit is 4 MiB. Raise it with `SetMaxBodySize` (bytes) before `Handler()`. With Fiber, raise `fiber.Config.BodyLimit` too. See [Request body limit](./mounting.md#request-body-limit).

## My tables have borders I did not add

goweasy adds built-in styles to every document, including borders and bold headers on tables. Turn them off with the `Built-in styles` switch in the designer's page settings. See [Built-in styles](./templates-reference.md#built-in-styles) and [Templates & Handlebars](./templates.md#a-table).

## The designer preview needs a parameter such as invoiceId

The designer calls your data source's `Fetch` without your parameters. The data source test sends `{limit: 5}` and the Preview sends the template's `staticParams`. Make `Fetch` return sample data when the parameter is empty. See [Data flow](./templates-reference.md#data-flow).

## Can I put goweasy in front of another handler?

Yes. `Handler()` matches the full request path, so a small middleware can send the base path to it and everything else to the next handler. See [As middleware in front of another handler](./mounting.md#as-middleware-in-front-of-another-handler).
