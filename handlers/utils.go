package handlers

import (
	"net/http"
)

func checkFailedEncode(w http.ResponseWriter, err error) {
	if err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}