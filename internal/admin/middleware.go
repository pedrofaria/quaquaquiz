package admin

import "net/http"

// TokenHeader is the header the SPA uses after reading ?token= from the URL
// (V-04). The query parameter keeps working so the printed link is enough.
const TokenHeader = "X-QQ-Token"

// TokenFromRequest reads the panel token from the header or the query string.
func TokenFromRequest(r *http.Request) string {
	if v := r.Header.Get(TokenHeader); v != "" {
		return v
	}
	return r.URL.Query().Get("token")
}

// Authorized reports whether the request carries the boot token.
func Authorized(r *http.Request, want string) bool {
	return Equal(TokenFromRequest(r), want)
}
