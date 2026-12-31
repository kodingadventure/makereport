# Designer tour
<!-- {% raw %} -->

The screenshots come from the example app in the makereport repository, so your data sources and templates will differ.

## Report list

The first screen lists saved reports with their name, description, data source and creation date. The pencil opens a report in the editor, and the trash can deletes it after you confirm. `New Report`, at the top right, starts a new one. The list shows 50 reports at first; when there may be more, `Show more` below the table adds the next 50.

![The report list with a table of saved reports, each row showing a name, a description, a data source badge, a date and edit and delete buttons.](./assets/report-list.png)

An empty list shows `Create your first report` instead.

## New report

- **Report Name** is required.
- **Description** is optional.
- **Slug** is an optional, stable identifier. Your own code can call a report by its slug, so it keeps working if you rename the report. See [Templates & Handlebars](./templates.md#print-a-saved-report-from-code). It fills in from the name until you edit it yourself. A slug that is not empty must be unique.
- **Data Source** is one of the sources you registered with `RegisterDataSource`. It is optional; without one the template has no data.

When you pick a data source, the form lists its fields with their types. makereport reads them from a sample fetch, so you do not declare fields anywhere. If the fetch fails, a message appears under `Data Source`. The reason is in the server log, unless your data source wraps the error in `makereport.PublicError`. You can still create the report: if the data source needs parameters, enter them under [Sample parameters](#sample-parameters) in the editor.

![The new report form with the name Monthly orders, the slug monthly-orders and the orders data source selected, with its fields listed below.](./assets/create-report-wizard.png)

`Create — Open Designer` saves the report and opens the editor. `Back` leaves without saving.

## The editor

The editor header has `Back`, `Download PDF` and `Save Report`. Next to `Save Report`, `Unsaved changes` shows while there is something to save, and `Saved` after you save. The left panel, REPORT DETAILS, has three sections: `Report Settings` (the name, description and slug), `Data Settings` (the data source and [Sample parameters](#sample-parameters)) and `Page Settings` (page size, unit, orientation, margins and the `Built-in styles` switch). The right panel, AVAILABLE FIELDS, lists the fields of the data source as ready-to-use `{{field}}` tags with their types. The tabs in the middle hold the template itself.

### Sample parameters

`Sample parameters` shows under `Data Source` once a data source is selected. Its values go to the data source when the designer reads the fields, shows the Preview and runs `Download PDF`. They are saved with the report, but printing does not use them: your app sends its own parameters. A parameter only picks the data: it is not a field, so you cannot use it as `{{name}}` in the template.

- `Rows` takes one parameter per row: a name, a type (`Text`, `Number` or `Yes/No`) and a value. Pick the type your data source expects. `Add parameter` adds a row; the data source ignores a name it does not read. A data source that [declares its parameters](./go-api.md#data-sources-from-a-function) shows them first, under `Known parameters`, with their names and types fixed, so you only enter the values. A fixed row left empty sends nothing for that parameter.
- `JSON` takes a JSON object, such as `{"id": 7}`. `Rows` is off when a value is a list, an object, `null` or an integer too large to keep exactly.

If the data cannot be read with these values, the message shows under them. With no sample parameters set, it shows under `Data Source`, with a hint. Either way the Preview tab only points to `Data Settings`. Other errors, such as a template error or a failed `Save Report` or `Download PDF`, still show in the error banner at the top of the editor.

A typed value applies when you leave the field; a choice or a removed row applies at once. An open Preview then renders again. A wrong entry is not sent: the designer keeps using the last valid values, counts the report as unsaved, and `Save Report` waits until you fix it. Choosing another data source clears the parameters; going back to the saved one before you save brings them back.

### Page Settings

`Unit`, under `Page Size`, is the unit of the page margins and of a custom size: `mm`, `cm`, `in` or `px`. Changing it converts the numbers, so the page stays the same size apart from rounding. A margin written in mixed units is shown in the first one. The margins of the header and footer have their own `Unit`, on the `Header & Footer` tab.

A named page size has an `Orientation`. `Custom` shows `Width` and `Height` instead, and they start from the size you had before. If a width or height is missing or zero, the field says so and the PDF is A4 until you enter a size.

### HTML Template

On the `HTML Template` tab you write the report as HTML with Handlebars tags. Typing `{{` offers the fields of your data source, block snippets such as `each` and `if`, helpers, and your uploaded images. The list narrows as you type, and after `{{asset ` it offers only images. The `Format` button tidies the HTML and `Help` explains the editor.

`Format` also checks that the Handlebars blocks fit the HTML tags around them, for example when a tag opens inside `{{#each}}` and closes outside it, or a block is never closed. It still formats, and shows a warning under the button with the line number. The warning goes away when you edit the template, or when you close it. It is a hint, not a validator: when in doubt it says nothing.

![The HTML Template tab with an invoice written as HTML with Handlebars tags, next to the report settings on the left and the available fields on the right.](./assets/editor-html.png)

There is no separate "computed field" feature. A computed value is a Handlebars expression in the template, such as `{{multiply qty price}}`. See [Templates & Handlebars](./templates.md).

Extra CSS for the report goes in the same tab.

### Header & Footer

The `Header & Footer` tab holds one template for the top of every page and one for the bottom. They are Handlebars too, and `Format` checks them the same way. The page number and the page count are available as `{{#page}}` and `{{#totalPages}}`: the `#` is required and there is no closing tag. Each has an optional margin override.

![The Header and Footer tab with a header template, a footer template that prints the page number, and the header's own margins.](./assets/editor-header-footer.png)

### Assets

The `Assets` and `Fonts` tabs need a storage that you set up in Go; see [Fonts & images](./fonts-and-images.md).

The `Assets` tab lists the images you can use in templates. `Upload image` adds a PNG, JPEG, GIF or WebP file, and you choose its asset ID; an SVG has to come from the [image folder](./fonts-and-images.md#images-from-a-folder). To use one, click `Insert` or type `{{asset` in the editor. `Insert` adds an `<img>` tag for it where your cursor last was, in the template, header or footer, or at the end of the template if you have not clicked in an editor yet. The trash icon deletes an image after you confirm.

![The Assets tab showing one image with its ID, its size, an Insert button and a delete button, and an Upload image button.](./assets/assets-panel.png)

### Fonts

The `Fonts` tab lists the font families your server has registered and which faces each one has. It is read-only: fonts come from a folder on the server, and `Refresh` rescans it.

![The Fonts tab listing three font families with their faces, and a Refresh button.](./assets/fonts-panel.png)

### Preview

The `Preview` tab renders the template with live data each time you open it. `Refresh` renders it again while the tab is open. After a failed read, `Refresh` also reads the fields again.

The preview shows the report on a sheet as large as one page, as set in `Page Settings`. A dashed line marks the page margins, and a line above the sheet names the size in your `Unit`, with the orientation for a named size. A sheet wider than the tab scrolls sideways; it is not scaled down. If the report's CSS has its own `@page` rule, the template lays out its pages itself, so the preview has no sheet and no size line.

The sheet is not split into pages: a longer report scrolls inside it. So `{{#page}}` and `{{#totalPages}}` both show 1; a note above the page says so when the template uses them. The PDF has the real numbers. When the template, header and footer are all empty, the tab says that the template is still empty. When rendering fails, the previous page is removed and the tab asks you to fix the problem in the error message and click `Refresh`.

The invoice in the screenshots has its own `@page` rule, so it shows without the sheet.

![The Preview tab showing a rendered invoice.](./assets/preview.png)

The preview can show up to two warnings above the page.

- **Some fields resolved to nothing** lists field paths that have no matching data, which is usually a typo. In the screenshot below, `{{this.cusotmer}}` is one. A single bare name such as `{{cusotmer}}` is not checked, because it could also be a helper. Neither are the arguments of helpers and blocks, such as `itemz` in `{{#each itemz}}`.
- **Some images, fonts or stylesheets were blocked** lists URLs that makereport refused to load, for example because their host is not allowed or because the path is relative. See [Security](./security.md#outside-urls-are-blocked).

![The Preview tab with two yellow warnings, one for a misspelled field and one for a blocked image URL, above a rendered invoice with a broken logo.](./assets/preview-warnings.png)

### Download PDF

`Download PDF` renders the same page through Fagus and downloads it as `<report name>.pdf`. If it fails, see the [FAQ](./faq.md).

`Save Report` stores your changes. It needs a report name and an HTML template that is not empty. Preview and PDF use what is on screen, saved or not. If you click `Back` with unsaved changes, the designer asks whether to discard them.

Next: [Templates & Handlebars](./templates.md)

<!-- {% endraw %} -->
