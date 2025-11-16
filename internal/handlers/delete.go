package handlers

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"
)

type DeleteDialogRequestBody struct {
	DialogID string `json:"dialog_id"`
}

func (h *DialogHandler) DeleteDialog(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var body DeleteDialogRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	h.logger.Info("Delete dialog by id", zap.String("dialogID", body.DialogID))

	if err := h.service.Delete(ctx, body.DialogID); err != nil {
		h.logger.Error("Error sending message: %v\n", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	h.logger.Info("Message deleted successfully %s\n", zap.String("dialogID", body.DialogID))

	w.WriteHeader(http.StatusOK)
}
