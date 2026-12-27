# Fonts & images
<!-- {% raw %} -->

This page answers one question: how do you use your own fonts and logos in a report?

Both come from places your server controls, so a template cannot reach for anything the server has not agreed to serve. Fonts and images can each come from a folder. Images can also be uploaded in the designer.

## Set up a storage for both

Create one local asset storage and tell makereport to use it for images and fonts:

```go
assets, err := makereport.NewLocalAssetStorage("./assets")
if err != nil {
	log.Fatalf("asset storage: %v", err)
}
engine.SetAssetStorage(assets)
engine.SetFontStorage(assets)
```

Do this at startup, before you serve requests.

## Fonts

makereport auto-discovers font files from a directory you configure at startup. There is no upload step: drop the files into a folder organized by family and makereport registers them automatically. Point makereport at the folder and scan once at startup:

```go
assets.SetFontDirectory("./fonts")
if err := assets.RescanFonts(context.Background()); err != nil {
	log.Printf("font scan failed: %v", err)
}
```

The directory structure should be flat — one folder per family, font files inside:

```
fonts/
  Lato/
    Lato-Regular.ttf
    Lato-Bold.ttf
    Lato-Italic.ttf
    Lato-BoldItalic.ttf
  Roboto/
    Roboto-Regular.ttf
    Roboto-Bold.ttf
```

Fonts are read only from a folder on disk. If you ship fonts inside your binary (for example with `embed.FS`), write them to a folder at startup and pass that folder to `assets.SetFontDirectory`.

makereport reads `.ttf`, `.otf`, `.woff` and `.woff2` files. `RescanFonts` reads each file's SFNT metadata to detect family, weight, and style, then groups them into the 4-slot model (Regular, Bold, Italic, BoldItalic). A file whose metadata cannot be read, such as WOFF2, is identified by its file name. Variable fonts are supported — a variable font file fills the Regular or Italic slot and carries a `font-weight` range for interpolation.

Other weights, such as Light or Medium, go into the nearest slot: up to 550 counts for Regular or Italic, above that for Bold or BoldItalic. A slot holds one file, and the file closest to 400 or 700 wins it. A file that gets no slot is skipped without a warning, and so is a family with no file for the Regular slot.

![The Fonts tab listing three font families with their faces, and a Refresh button.](./assets/fonts-panel.png)

Use a family by its name in the template's CSS (`RawCSS`; in the designer, `CSS Styles` on the `HTML Template` tab):

```css
body {
  font-family: 'Lato', sans-serif;
}
h1 {
  font-family: 'Roboto', sans-serif;
  font-weight: 700;
}
```

The CSS editor suggests the registered families when you type `font-family:`.

### Rescanning fonts at runtime

After you add or remove font files, click `Refresh` on the `Fonts` tab. The button is wired to `POST /api/fonts/rescan` (no body), which re-scans the configured directory. From Go:

```go
if err := assets.RescanFonts(ctx); err != nil {
	log.Printf("rescan failed: %v", err)
}
```

Each rescan does a full clear and rebuild — fonts removed from the directory are de-registered, new ones are picked up.

## Images from a folder

makereport can also discover image files from a directory, deriving human-readable asset IDs from filenames. Use this for logos, icons, and other static images referenced in templates via `{{asset "..."}}`.

Put all image files in one flat folder and scan it, the same way:

```go
assets.SetImageDirectory("./images")
if err := assets.RescanImages(context.Background()); err != nil {
	log.Printf("image scan failed: %v", err)
}
```

```
images/
  logo.svg
  farmer-1.jpg
  icon-cart.png
```

Filenames are normalized into valid asset IDs:

| Filename          | Asset ID      |
| ----------------- | ------------- |
| `logo.svg`        | `logo`        |
| `farmer-1.jpg`    | `farmer-1`    |
| `My Photo.jpeg`   | `my-photo`    |
| `icon_cart.png`   | `icon-cart`   |

A file whose name does not give a valid ID, such as `logo.v2.png` with its extra dot, is skipped without a warning.

Two files normalizing to the same ID (e.g. `Logo.png` vs `logo.PNG`) cause a scan error — rename or remove the duplicate.

After you add or remove files, call `POST /api/images/rescan` (no body) to re-scan. Each rescan does a full clear and rebuild.

## Use an image in a template

Refer to an image by its ID with the `asset` helper:

```handlebars
<img src="{{asset "logo"}}" alt="Logo">
<img src="{{asset "farmer-1"}}" alt="Farmer">
```

On the `HTML Template` and `Header & Footer` tabs, typing `{{` also offers your assets by ID, and after `{{asset ` only images are offered.

## Upload an image in the designer

The `Assets` tab uploads a one-off image. Pick a file and choose an asset ID (lowercase letters, numbers and hyphens). `Insert` adds the `<img>` tag for it where your cursor last was, in the template, header or footer, or at the end of the template if you have not clicked in an editor yet.

![The Assets tab showing one image with its ID, its size, an Insert button and a delete button, and an Upload image button.](./assets/assets-panel.png)

Uploaded files are stored in the `baseDir` you pass to `NewLocalAssetStorage` (`./assets` above) — the asset ID becomes the filename. Each upload also gets a small metadata file next to it (`company-logo.meta.json`: original name, MIME type, size, dimensions, creation time):

```
./assets/
  company-logo            ← uploaded bytes
  company-logo.meta.json  ← its metadata
```

The `Assets` tab is rebuilt from `baseDir` when the app restarts, so uploaded images survive a restart. Don't delete the `*.meta.json` files by hand: without one, the asset still shows up but is named after its ID and its original filename is lost. Files already in `baseDir` without a metadata file are picked up the same way. If a scanned image derives the same ID as an uploaded asset, the uploaded asset wins.

This is separate from the filesystem scan. Both flows coexist:

- **Filesystem scan** — bulk images from a configured directory, IDs derived from filenames, no copy made (source directory is the single source of truth).
- **HTTP upload** — one-off images from the designer UI, stored in `baseDir` with a human-chosen ID.

## Images and fonts from other websites

A URL on another site is blocked unless you allow its host. See [Security](./security.md#remote-images-and-fonts).

Next: [Security](./security.md)

<!-- {% endraw %} -->
