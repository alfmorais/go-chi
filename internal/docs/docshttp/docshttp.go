package docshttp

import (
	"net/http"
)

func BrunoAutomaticDocs(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "internal/docs/templates/Products-documentation.html")
}
