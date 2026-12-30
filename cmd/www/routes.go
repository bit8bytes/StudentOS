package main

import (
	"net/http"

	"github.com/bit8bytes/StudentOS/assets"
)

func (app *application) routes() http.Handler {
	antiCSRF := http.NewCrossOriginProtection()
	logRequest := newRequestLogger(app.logger)
	recoverPanic := newPanicRecoverer(app.logger)

	htmlMux := http.NewServeMux()
	htmlMux.Handle("GET /assets/", assets.ServeStaticFiles())
	htmlMux.HandleFunc("/", app.html.Handle(app.getLanding))
	htmlMux.HandleFunc("GET /product", app.html.Handle(app.getProduct))
	htmlMux.HandleFunc("GET /operating-models", app.html.Handle(app.getOperatingModels))
	htmlMux.HandleFunc("GET /imprint", app.html.Handle(app.getImprint))
	htmlMux.HandleFunc("GET /privacy", app.html.Handle(app.getPrivacy))
	htmlMux.HandleFunc("GET /about", app.html.Handle(app.getAbout))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /sitemap.xml", getSitemapXML)
	mux.HandleFunc("GET /robots.txt", getRobotsTxt)
	mux.HandleFunc("GET /llms.txt", getLLMSTxt)
	mux.Handle("/", withSecurityHeaders(withMaxBodySize(antiCSRF.Handler(htmlMux))))

	return withTrace(
		withNonce(
			recoverPanic.handler(
				logRequest.handler(mux))))
}
