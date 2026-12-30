// Package main is the entry point for the bit8bytes web server.
package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/bit8bytes/StudentOS/assets"
	"github.com/bit8bytes/x/httperr"
	"github.com/bit8bytes/x/nonce"
)

type templateData struct {
	Nonce       nonce.Nonce
	Year        int
	CurrentPath string
}

func (app *application) newTemplateData(r *http.Request) templateData {
	return templateData{
		Nonce:       nonce.From(r.Context()),
		Year:        time.Now().Year(),
		CurrentPath: r.URL.Path,
	}
}

func (app *application) getLanding(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/start.tmpl", app.newTemplateData(r))
}

func (app *application) getProduct(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/product.tmpl", app.newTemplateData(r))
}

func (app *application) getOperatingModels(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/operating-models.tmpl", app.newTemplateData(r))
}

func (app *application) getImprint(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/imprint.tmpl", app.newTemplateData(r))
}

func (app *application) getPrivacy(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/privacy.tmpl", app.newTemplateData(r))
}

func (app *application) getAbout(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/about.tmpl", app.newTemplateData(r))
}

func getSitemapXML(w http.ResponseWriter, _ *http.Request) {
	data, _ := assets.Files.ReadFile("static/sitemap.xml")
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data)
}

func getLLMSTxt(w http.ResponseWriter, _ *http.Request) {
	data, _ := assets.Files.ReadFile("static/llms.txt")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data)
}

func getRobotsTxt(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = fmt.Fprint(w, "User-agent: *\nAllow: /\n\nSitemap: https://bit8bytes.com/sitemap.xml\n")
}
