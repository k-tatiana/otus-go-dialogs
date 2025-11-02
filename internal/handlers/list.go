package handlers

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"
)

type ListDialogRequestBody struct {
	FirstUserID  string `json:"first_user_id"`
	SecondUserID string `json:"second_user_id"`
}

func (h *DialogHandler) ListDialog(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var body ListDialogRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.logger.Error("Invalid JSON", zap.Error(err))
		return
	}
	dialogs, err := h.service.List(ctx, body.FirstUserID, body.SecondUserID)
	if err != nil {
		h.logger.Error("Error listing messages", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(dialogs)
	if err != nil {
		h.logger.Error("Error encoding response", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	h.logger.Info("List dialog between users", zap.String("firstUserID", body.FirstUserID), zap.String("secondUserID", body.SecondUserID))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}
