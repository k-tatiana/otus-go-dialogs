package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"

	"otus/go-server-dialogs/internal/models"
)

type dialogServiceWithMetrics struct {
	next *DialogService
}

var (
	dialogOpsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "dialog_operations_total",
			Help: "Total number of dialog business operations.",
		},
		[]string{"operation"},
	)

	dialogOpsErrorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "dialog_operation_errors_total",
			Help: "Total number of failed dialog business operations.",
		},
		[]string{"operation"},
	)

	dialogOpsDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "dialog_operation_duration_seconds",
			Help:    "Duration of dialog business operations in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)
)

func init() {
	prometheus.MustRegister(dialogOpsTotal)
	prometheus.MustRegister(dialogOpsErrorsTotal)
	prometheus.MustRegister(dialogOpsDurationSeconds)
}

func WrapDialogServiceWithMetrics(next *DialogService) *dialogServiceWithMetrics {
	return &dialogServiceWithMetrics{next: next}
}

func (s *dialogServiceWithMetrics) Send(ctx context.Context, fromUserID, toUserID string, message string, dialogID uuid.UUID) error {
	const op = "send"
	start := time.Now()
	defer func() {
		dialogOpsTotal.WithLabelValues(op).Inc()
		dialogOpsDurationSeconds.WithLabelValues(op).Observe(time.Since(start).Seconds())
	}()

	if err := s.next.Send(ctx, fromUserID, toUserID, message, dialogID); err != nil {
		dialogOpsErrorsTotal.WithLabelValues(op).Inc()
		return err
	}

	return nil
}

func (s *dialogServiceWithMetrics) List(ctx context.Context, firstUserID, secondUserID string) ([]models.Dialog, error) {
	const op = "list"
	start := time.Now()
	defer func() {
		dialogOpsTotal.WithLabelValues(op).Inc()
		dialogOpsDurationSeconds.WithLabelValues(op).Observe(time.Since(start).Seconds())
	}()

	res, err := s.next.List(ctx, firstUserID, secondUserID)
	if err != nil {
		dialogOpsErrorsTotal.WithLabelValues(op).Inc()
		return nil, err
	}
	return res, nil
}

func (s *dialogServiceWithMetrics) Delete(ctx context.Context, dialogID string) error {
	const op = "delete"
	start := time.Now()
	defer func() {
		dialogOpsTotal.WithLabelValues(op).Inc()
		dialogOpsDurationSeconds.WithLabelValues(op).Observe(time.Since(start).Seconds())
	}()

	if err := s.next.Delete(ctx, dialogID); err != nil {
		dialogOpsErrorsTotal.WithLabelValues(op).Inc()
		return err
	}
	return nil
}
