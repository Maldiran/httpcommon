package httpcommon

import (
	"net/http"
	"net/url"
)

// Returns a string containing URL-escaped value of the path query parameter or current endpoint path
func PathRedirect(r *http.Request) string {
	path := r.URL.Query().Get("path")
	if path == "" {
		path = r.URL.Path
	}
	return url.QueryEscape(path)
}

// Redirects to the website root path, preserving the "path" query parameter
func RedirectRoot(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/?path="+PathRedirect(r), http.StatusSeeOther)
}

// Refreshes the website by redirecting to current request URI
func Refresh(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, r.URL.RequestURI(), http.StatusSeeOther)
}

// Redirects to path query parameter. Can only redirect in the same host (to prevent security issues)
func RedirectGetPath(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if len(path) > 0 && path[0] != '/' {
		path = "/"
	}
	http.Redirect(w, r, r.URL.Host+path, http.StatusSeeOther)
}
