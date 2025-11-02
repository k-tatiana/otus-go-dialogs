package handlers

import (
	"context"
	"otus/go-server-dialogs/internal/models"

	"go.uber.org/zap"
)

type DialogService interface {
	Send(ctx context.Context, fromUserID, toUserID string, message string) error
	List(ctx context.Context, firstUserID, secondUserID string) ([]models.Dialog, error)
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
