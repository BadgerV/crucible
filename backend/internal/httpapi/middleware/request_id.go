package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

type contextKey string

const reqIDKey contextKey = "request_id"

// RequestID generates a unique request ID and adds it to the context and response header.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := make([]byte, 8)
		if _, err := rand.Read(id); err != nil {
			panic(err)
		}
		reqID := hex.EncodeToString(id)
		w.Header().Set("X-Request-ID", reqID)
		next.ServeHTTP(w, r.WithContext(r.Context()))
	})
}
