package handlers

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"otus/go-server-dialogs/internal/models"
)

type DialogService interface {
	Send(ctx context.Context, fromUserID, toUserID string, message string, dialog_id uuid.UUID) error
	List(ctx context.Context, firstUserID, secondUserID string) ([]models.Dialog, error)
	Delete(ctx context.Context, dialogID string) error
}

type DialogHandler struct {
	service DialogService
	logger  *zap.Logger
}

func NewDialogHandler(service DialogService, logger *zap.Logger) *DialogHandler {
	return &DialogHandler{
		service: service,
		logger:  logger,
	}
}
