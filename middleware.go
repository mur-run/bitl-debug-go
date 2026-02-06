package bitl

import (
	"net/http"
	"time"
)

// Middleware returns an HTTP middleware that logs requests to BitL Debug Bar.
// Works with standard net/http handlers.
//
// Usage:
//
//	mux := http.NewServeMux()
//	mux.HandleFunc("/", handler)
//	http.ListenAndServe(":8080", bitl.Middleware(mux))
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !config.Enabled {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()
		
		// Wrap ResponseWriter to capture status code
		wrapped := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		
		next.ServeHTTP(wrapped, r)
		
		duration := float64(time.Since(start).Milliseconds())
		
		// Convert headers
		headers := make(map[string]string)
		for k, v := range r.Header {
			if len(v) > 0 {
				headers[k] = v[0]
			}
		}
		
		LogRequest(r.Method, r.URL.Path, wrapped.status, duration, headers)
	})
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (w *responseWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
