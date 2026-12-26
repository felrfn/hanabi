//go:build !embedui

package web

import (
	"net/http"
)

const fallbackHTML = `<!doctype html>
<html lang="en-US">
  <head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Hanabi</title></head>
  <body><div id="root">Hanabi UI not built. Run pnpm --dir ui build.</div></body>
</html>`

func New() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(fallbackHTML))
	})
}
