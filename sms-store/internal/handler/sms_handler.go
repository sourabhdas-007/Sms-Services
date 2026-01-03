package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/sms-store/internal/service"
)

type SmsHandler struct {
	smsService *service.SmsService
}
func NewSmsHandler(smsService *service.SmsService) *SmsHandler {
	return &SmsHandler{
		smsService: smsService,
	}
}

func (h *SmsHandler) GetUserMessages(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	userID := extractUserID(path)

	if userID == "" {
		log.Printf("Invalid request: missing userId in path")
		respondWithError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	log.Printf("Fetching messages for userId=%s", userID)

	response, err := h.smsService.GetUserMessages(userID)
	if err != nil {
		log.Printf("Error fetching messages for userId=%s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch messages")
		return
	}

	respondWithJSON(w, http.StatusOK, response)
}

func (h *SmsHandler) Health(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{
		"status": "healthy",
		"service": "SMS Store Service",
	}
	respondWithJSON(w, http.StatusOK, response)
}

func extractUserID(path string) string {
	var userID string
	const prefix = "/v1/user/"
	const suffix = "/messages"
	
	if len(path) < len(prefix)+len(suffix) {
		return ""
	}
	
	if path[:len(prefix)] != prefix {
		return ""
	}
	
	remaining := path[len(prefix):]
	suffixIndex := len(remaining) - len(suffix)
	
	if suffixIndex <= 0 || remaining[suffixIndex:] != suffix {
		return ""
	}
	
	userID = remaining[:suffixIndex]
	return userID
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling JSON response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Internal server error"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}
