package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SendDialogRequestBody struct {
	Message    string `json:"text"`
	FromUserID string `json:"from_user_id"`
	ToUserID   string `json:"to_user_id"`
}

func (h *DialogHandler) SendDialog(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var body SendDialogRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	h.logger.Info("Send dialog to user", zap.String("userId", body.ToUserID))

	message := body.Message
	if message == "" {
		http.Error(w, "Message cannot be empty", http.StatusBadRequest)
		return
	}
	h.logger.Info("Message: %s\n", zap.String("message", message))

	dialogID := uuid.New()

	if err := h.service.Send(ctx, body.FromUserID, body.ToUserID, message, dialogID); err != nil {
		h.logger.Error("Error sending message: %v\n", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	h.logger.Info("Message sent to user %s\n", zap.String("toUserId", body.ToUserID))

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"dialog_id": "` + dialogID.String() + `"}`))
	w.WriteHeader(http.StatusOK)
}
