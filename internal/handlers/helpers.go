package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/malachi190/proxy-creds-backend/pkg/errors"
	"golang.org/x/crypto/bcrypt"
)

func jsonResponse(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}

func errorResponse(w http.ResponseWriter, code int, msg string) {
	jsonResponse(w, code, map[string]string{
		"error": msg,
	})
}

func appErrorResponse(w http.ResponseWriter, err error) {
	if appErr, ok := errors.IsAppError(err); ok {
		appErr.HTTPError(w)
		return
	}
	errorResponse(w, http.StatusInternalServerError, "internal server error")
}

func hash(str string) string {
	hashed, _ := bcrypt.GenerateFromPassword([]byte(str), bcrypt.DefaultCost)
	return string(hashed)
}
