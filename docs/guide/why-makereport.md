# Why makereport

This page answers one question: is makereport the right choice for your app?

## When it fits

- Your server is written in Go, and you want the designer and the PDF output inside it rather than in a second service.
- The people who write the reports know some HTML, or have a developer who sets up the template for them.
- Reports change more often than you want to release your app. A template is saved data, so changing one needs no deploy.
- You print invoices, receipts, lists or long tables, and you do not want to run a browser on the server.

## When to choose something else

- **You want to drag fields onto a page.** The designer is an HTML and CSS editor with a preview, not a drawing tool. Look at [pdfme](https://pdfme.com/).
- **Your authors work in Word or Excel, or you need such files as output.** makereport makes HTML and PDF only. Look at [Carbone](https://carbone.io/) or [jsreport](https://jsreport.net/).
- **Your template draws with JavaScript**, for example with a chart library. [Fagus](https://github.com/nforst/fagus) runs no scripts, so the chart would be missing from the PDF. Draw it as SVG in Go, or use a browser through [Puppeteer](https://pptr.dev/) or the Chromium routes of [Gotenberg](https://gotenberg.dev/).
- **You need PDF/A or accessible (tagged) PDF files.** makereport's built-in generator does not make them. [Gotenberg](https://gotenberg.dev/) does, and so does [Fagus](https://github.com/nforst/fagus) when you run it yourself.
- **You need user accounts, a render queue or limits on renders out of the box.** makereport leaves these to your app. See [Security](./security.md).

Also consider how young the parts are. makereport is pre-1.0, and [Fagus](https://github.com/nforst/fagus) had its first release in 2026 and is mostly the work of one developer. If [Fagus](https://github.com/nforst/fagus) stops suiting you, you can put another engine behind the `PDFGenerator` interface. See [Extension points](./go-api.md#extension-points).

## Compared with other tools

| Tool                                  | What it is                                 | Report designer                    | Templates                              | Makes the PDF with                     | License                                                                                                   |
| ------------------------------------- | ------------------------------------------ | ---------------------------------- | -------------------------------------- | -------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| makereport                            | Go library                                 | Code editor, embeds in your app    | HTML, CSS and Handlebars               | [Fagus](https://github.com/nforst/fagus)                                  | MIT                                                                                                       |
| [Puppeteer](https://pptr.dev/)        | Node.js library that controls a browser    | No                                 | Any web page                           | Chrome or Firefox                      | Apache-2.0                                                                                                |
| [Gotenberg](https://gotenberg.dev/)   | HTTP service in a Docker container         | No                                 | Web pages, HTML, Markdown, Office files | Its own converter, Chromium, LibreOffice | MIT                                                                                                       |
| [jsreport](https://jsreport.net/)     | Node.js server, can run inside a Node app  | Code editor, its own web app       | HTML with Handlebars, and other kinds  | Chrome, and other ways                 | LGPL-3.0 in the repository; [a paid license](https://jsreport.net/buy) for commercial use with more than 5 templates |
| [Carbone](https://carbone.io/)        | HTTP service or Node.js library            | Office programs, or its own studio, which can be embedded | Word, Excel, LibreOffice, HTML, others | LibreOffice, and other converters      | [Source-available](https://github.com/carboneio/carbone/blob/master/LICENSE.md), with paid features       |
| [pdfme](https://pdfme.com/)           | TypeScript library for Node.js and browser | Drag and drop, embeds in your app  | JSON: fields at positions on a page    | Its own generator                      | MIT                                                                                                       |

We read the projects' own sites and repositories in December 2026. Check them again before you decide, above all for licenses.

## Speed and memory

makereport starts one [Fagus](https://github.com/nforst/fagus) process per PDF and ends it afterwards, so there is no engine in memory between reports. We compared that with Chromium kept open and driven by Puppeteer, so the Chromium columns include the Node.js process that Puppeteer runs in. Both printed a table with the same rows and columns:

| Table                   | makereport: time | Chromium: time | makereport: peak memory | Chromium: peak memory |
| ----------------------- | ---------------: | -------------: | ----------------------: | --------------------: |
| 10 rows, 1 page         |            22 ms |          77 ms |            under 25 MiB |               186 MiB |
| 1,000 rows, 23 pages    |           180 ms |         340 ms |                  33 MiB |               300 MiB |
| 5,000 rows, 114 pages   |             1.0 s |          2.3 s |                 117 MiB |               867 MiB |

Between PDFs, the open Chromium and Node.js held about 150 MiB. Starting both for every PDF took 0.6 to 0.7 seconds for the two smaller tables, measured in one round.

This is one kind of document on one machine. Measure your own reports before you plan a server around these numbers. We did not measure many PDFs at the same time, and makereport does not limit them: see [Limit PDF renders](./security.md#limit-pdf-renders).

How we measured, in December 2026:

- Median time of 5 to 20 PDFs, one after another, averaged over two rounds. Memory is the highest value in either round. It is what making the PDF added to the test program, without file-backed memory such as the program files, so a process monitor shows more on both sides. The 10-row makereport run is too short to sample, so the table gives an upper limit for it.
- Docker on an Apple M2 (Linux arm64), limited to 2 CPUs and 1 GB of memory.
- [Fagus](https://github.com/nforst/fagus) 1.5.1 and Chromium 156 with puppeteer-core. JavaScript was off and `tagged` was `false`, because makereport does neither.
- The makereport time covers filling in the Handlebars template, and a header and footer with page numbers. Chromium got finished HTML and printed no header or footer. The fonts differed too: Chromium loaded a 0.4 MB embedded font for each PDF, while makereport used an installed one. We did not measure how much each of these differences matters.

Next: [Quick start](./quick-start.md)
