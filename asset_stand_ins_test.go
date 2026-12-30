package makereport_test

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kodingadventure/makereport"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// captureGenerator is a host's own PDFGenerator: it keeps the HTML it is given.
type captureGenerator struct{ html string }

func (g *captureGenerator) Generate(_ context.Context, html []byte) ([]byte, error) {
	g.html = string(html)
	return []byte("%PDF-"), nil
}

func renderForGenerator(t *testing.T, config *makereport.ReportConfig) (html, dir string) {
	t.Helper()
	dir = t.TempDir()
	storage, err := makereport.NewLocalAssetStorage(dir)
	require.NoError(t, err)
	for _, id := range []string{"logo", "seal"} {
		_, err = storage.Create(context.Background(), id, id+".png", "image/png", bytes.NewReader([]byte("png")))
		require.NoError(t, err)
	}
	gen := &captureGenerator{}
	engine := makereport.New()
	engine.SetAssetStorage(storage)
	engine.SetPDFGenerator(gen)
	_, err = engine.RenderPDF(context.Background(), config, nil)
	require.NoError(t, err)
	return gen.html, filepath.ToSlash(dir)
}

func TestRenderPDF_AssetReachesGeneratorAsFileURL(t *testing.T) {
	html, dir := renderForGenerator(t, &makereport.ReportConfig{
		RawHeaderHTML: `<img src="{{asset "logo"}}">{{#continuationNotice}}more{{/continuationNotice}}`,
		RawHTML:       `<img src="{{asset "logo"}}"><img src="{{asset "seal"}}">`,
		RawFooterHTML: `<img src="{{asset "seal"}}">`,
	})

	// A header with a continuation notice is written twice, so the logo is
	// there three times.
	assert.Equal(t, 3, strings.Count(html, dir+"/logo\""))
	assert.Equal(t, 2, strings.Count(html, dir+"/seal\""))
	assert.NotContains(t, html, "makereport-asset-")
}

func TestRenderPDF_ReshapedAssetDoesNotRevealServerPath(t *testing.T) {
	cases := map[string]string{
		"upper case":     `{{uppercase (asset "logo")}}`,
		"cut":            `{{substr (asset "logo") 7 500}}`,
		"split":          `{{#each (split (asset "logo") "-")}}<i>{{this}}</i>{{/each}}`,
		"inside a block": `{{#with (asset "logo")}}{{substr this 5 500}}{{/with}}`,
	}
	for name, template := range cases {
		t.Run(name, func(t *testing.T) {
			html, dir := renderForGenerator(t, &makereport.ReportConfig{
				RawHeaderHTML: template,
				RawHTML:       template,
				RawFooterHTML: template,
			})

			assert.NotContains(t, strings.ToLower(html), strings.ToLower(filepath.Base(filepath.Dir(dir))))
		})
	}
}
