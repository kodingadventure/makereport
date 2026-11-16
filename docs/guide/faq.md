# FAQ

This page answers one question: what do you do when something does not work?

## Download PDF fails, or WeasyPrint is not found

goweasy runs WeasyPrint through `python3`. Install WeasyPrint 70.0 or newer for that Python, or set the `PYTHON_PATH` environment variable to a Python that has it. See [Requirements](../../README.md#requirements). The preview does not need WeasyPrint, so it keeps working.

## My report is gone after a restart

The default storage keeps reports in memory. Give goweasy your own storage with `SetStorage`. See [Programmatic usage](../../README.md#programmatic-usage) and [Extension points](../../README.md#extension-points).

## An image shows in the preview but not in the PDF, or is blocked

A URL on another website is blocked until you allow its host with `SetAllowedHosts`. The preview lists the blocked URLs. See [Security](./security.md#outside-urls-are-blocked).

## The designer does not load under a path

Mount the handler at the base path and do not wrap it in `http.StripPrefix`. Call `SetBasePath` before `Handler()`. See [Mounting under a non-root path](../../README.md#mounting-under-a-non-root-path).

## Fiber or net/http?

Either. The root package uses only `net/http`. Fiber v3 is supported through `fiberadapter`, which is the only package that imports Fiber. chi, Gin and Echo work through `Handler()`. See [Quick start](./quick-start.md#use-fiber-instead-of-nethttp) and [Mounting on your server](../../README.md#mounting-on-your-server).

## Can I put the designer inside my React app?

Yes. goweasy serves the designer as a custom element, and the README shows a small React wrapper. See [Embedding the designer as a React component](../../README.md#embedding-the-designer-as-a-react-component).

## How does the browser send my auth token?

The designer widget can forward your app's token on each request. See [Forwarding your app's auth to the widget](../../README.md#forwarding-your-apps-auth-to-the-widget).

## A request is rejected as too large

The limit is 4 MiB. Raise it with `SetMaxBodySize` (bytes) before `Handler()`. With Fiber, raise `fiber.Config.BodyLimit` too. See [Request body limit](../../README.md#request-body-limit).
