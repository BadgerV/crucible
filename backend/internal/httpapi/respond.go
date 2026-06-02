package httpapi

import (
	"net/http"

	"github.com/crucible/crucible/internal/httpapi/respond"
)

// JSON writes a JSON response with the given status code.
func JSON(w http.ResponseWriter, status int, data any) {
	respond.JSON(w, status, data)
}

// Error writes a JSON error response.
func Error(w http.ResponseWriter, status int, message string, extra ...string) {
	respond.Error(w, status, message, extra...)
}

// OK writes a 200 JSON response.
func OK(w http.ResponseWriter, data any) {
	respond.OK(w, data)
}
