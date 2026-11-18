# Fonts & images

This page answers one question: how do you use your own fonts and logos in a report?

Both come from places your server controls, so a template cannot reach for anything the server has not agreed to serve. Fonts and images can each come from a folder. Images can also be uploaded in the designer.

## Set up a storage for both

Create one local asset storage and tell goweasy to use it for images and fonts:

```go
assets, err := goweasy.NewLocalAssetStorage("./assets")
if err != nil {
	log.Fatalf("asset storage: %v", err)
}
gw.SetAssetStorage(assets)
gw.SetFontStorage(assets)
```

Uploaded images are stored in `./assets`. Do this at startup, before you serve requests.

## Fonts

Put font files in a folder with one subfolder per family, then point goweasy at it and scan once at startup:

```go
assets.SetFontDirectory("./fonts")
if err := assets.RescanFonts(context.Background()); err != nil {
	log.Printf("font scan failed: %v", err)
}
```

```
fonts/
  Lato/
    Lato-Regular.ttf
    Lato-Bold.ttf
  Roboto/
    Roboto-Regular.ttf
```

Fonts are read only from a folder on disk. If you ship fonts inside your binary (for example with `embed.FS`), write them to a folder at startup and pass that folder to `assets.SetFontDirectory`.

goweasy reads `.ttf`, `.otf`, `.woff` and `.woff2` files. Add or remove files later, then click `Refresh` on the `Fonts` tab, or call `RescanFonts` again. More in [Fonts](../../README.md#fonts).

![The Fonts tab listing three font families with their faces, and a Refresh button.](./assets/fonts-panel.png)

Use a family in the template's CSS by its name:

```css
body {
  font-family: 'Lato', sans-serif;
}
```

The CSS editor suggests the registered families when you type `font-family:`.

## Images from a folder

Put image files in one flat folder and scan it, the same way:

```go
assets.SetImageDirectory("./images")
if err := assets.RescanImages(context.Background()); err != nil {
	log.Printf("image scan failed: %v", err)
}
```

The file name becomes the asset ID: `logo.svg` is `logo` and `My Photo.jpeg` is `my-photo`. See [Images](../../README.md#images) for the rules.

## Use an image in a template

Refer to an image by its ID with the `asset` helper:

```handlebars
<img src="{{asset "logo"}}" alt="Logo">
```

On the `HTML Template` tab, typing `{{` also offers your assets by ID.

## Upload an image in the designer

The `Assets` tab uploads a one-off image. Pick a file and choose an asset ID (lowercase letters, numbers and hyphens). `Insert` adds the `<img>` tag for it to the end of your template.

![The Assets tab showing one image with its ID, its size, an Insert button and a delete button, and an Upload image button.](./assets/assets-panel.png)

## Images and fonts from other websites

A URL on another site is blocked unless you allow its host. See [Security](./security.md#outside-urls-are-blocked).

Next: [Security](./security.md)
