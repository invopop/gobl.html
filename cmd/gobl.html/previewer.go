package main

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"sync"

	"github.com/invopop/gobl"
	goblhtml "github.com/invopop/gobl.html"
	"github.com/invopop/gobl.html/internal/catalog"
	"github.com/invopop/gobl.html/internal/previewer"
	"github.com/invopop/popui.go"
	"github.com/labstack/echo/v4"
)

const examplesDir = "examples"

// previewerHandler serves the previewer at /: the page, the example catalog
// and the raw example files. The examples themselves render through the
// /:filename route the serve command registers.
type previewerHandler struct {
	catalogOnce sync.Once
	entries     []catalog.Entry
}

func newPreviewer() *previewerHandler {
	return &previewerHandler{}
}

func (p *previewerHandler) register(e *echo.Echo) {
	e.StaticFS(popui.AssetPath, popui.Assets)
	e.GET("/", p.index)
	e.GET("/previewer.js", func(c echo.Context) error {
		return c.Blob(http.StatusOK, "text/javascript; charset=utf-8", previewer.Script)
	})
	e.GET("/api/catalog", p.catalog)
	e.GET("/api/examples/:filename", p.example)
}

func (p *previewerHandler) index(c echo.Context) error {
	c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextHTMLCharsetUTF8)
	return previewer.Page(p.scan(c)).Render(c.Request().Context(), c.Response())
}

// scan describes the examples once per process; rendering each one to
// detect QR codes takes well under a second for the whole set. The scan
// runs under its own context rather than the first request's, so a client
// that disconnects mid-scan cannot leave a partial catalog cached.
func (p *previewerHandler) scan(c echo.Context) []catalog.Entry {
	p.catalogOnce.Do(func() {
		render := func(ctx context.Context, env *gobl.Envelope) ([]byte, error) {
			return goblhtml.Render(ctx, env)
		}
		entries, errs := catalog.Scan(context.Background(), examplesDir, render)
		for _, err := range errs {
			c.Logger().Warnf("catalog: %v", err)
		}
		p.entries = catalog.Fold(entries)
	})
	return p.entries
}

func (p *previewerHandler) catalog(c echo.Context) error {
	return c.JSON(http.StatusOK, p.scan(c))
}

func (p *previewerHandler) example(c echo.Context) error {
	fn := filepath.Base(c.Param("filename"))
	if !strings.HasSuffix(fn, ".json") {
		return echo.NewHTTPError(http.StatusNotFound)
	}
	return c.File(filepath.Join(examplesDir, fn))
}
