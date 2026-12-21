package htmlements

import "net/http"

// Render streams a page or fragment using the request context. Once the
// status is sent, log rendering errors rather than writing another response.
func Render(w http.ResponseWriter, r *http.Request, status int, view Component) error {
	ctx := r.Context()
	if err := ctx.Err(); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	return view.Render(ctx, w)
}
