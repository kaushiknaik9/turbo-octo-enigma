package response

import (
	"encoding/json"
	"net/http"
)

func SendJsonResponse(w http.ResponseWriter, statuscode int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statuscode)

	json.NewEncoder(w).Encode(msg)
}
