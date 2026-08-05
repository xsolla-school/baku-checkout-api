package handlers

import (
	"encoding/json"
	"net/http"
)

func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	var request SignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := request.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.itemStore.SignUp(r.Context(), request.Username, request.Password); err != nil {
		http.Error(w, "username already taken", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
