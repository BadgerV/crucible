package respond

import (
	"encoding/json"
	"net/http"
)

// JSON writes a JSON response with the given status code.
func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// Error writes a JSON error response.
// If extra[0] is provided, it is set as the "code" field.
func Error(w http.ResponseWriter, status int, message string, extra ...string) {
	body := map[string]string{"error": message}
	if len(extra) > 0 {
		body["code"] = extra[0]
	}
	JSON(w, status, body)
}

// OK writes a 200 JSON response.
func OK(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, data)
}
