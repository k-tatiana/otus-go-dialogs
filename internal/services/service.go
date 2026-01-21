package services

import (
	"context"
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"github.com/google/uuid"
	dt "github.com/tarantool/go-tarantool/v2/datetime"

	"otus/go-server-dialogs/internal/models"
)

func absHashText(s1, s2 string) uint32 {
	// Get lexicographically least and greatest strings
	least := s1
	greatest := s2
	if strings.Compare(s1, s2) > 0 {
		least, greatest = s2, s1
	}

	// Concatenate least and greatest
	combined := least + greatest

	// Compute FNV-1a hash (32-bit)
	hasher := fnv.New32a()
	hasher.Write([]byte(combined))
	hashValue := int32(hasher.Sum32())

	// Return absolute value
	if hashValue < 0 {
		return uint32(-hashValue)
	}
	return uint32(hashValue)
}

const spaceName = "dialogs"

type Repo interface {
	GetBySecondary(spaceName string, whereClause uint64) ([]any, error)
	Insert(functionName string, args []any) ([]any, error)
	Delete(functionName string, args []any) ([]any, error)
}

type DialogService struct {
	repo Repo
}

func NewDialogService(repo Repo) *DialogService {
	return &DialogService{repo: repo}
}

func (d *DialogService) Send(ctx context.Context, fromUserID, toUserID string, message string, dialog_id uuid.UUID) error {
	var (
		ct  dt.Datetime
		err error
	)
	t := time.Now().UTC()
	createdAt := &t
	ct, err = dt.MakeDatetime(*createdAt)
	if err != nil {
		return fmt.Errorf("failed to convert time to datetime: %w", err)
	}

	args := []any{
		fromUserID,
		toUserID,
		message,
		ct,
		absHashText(fromUserID, toUserID),
		dialog_id.String(),
	}

	_, err = d.repo.Insert("dialogs", args)
	if err != nil {
		return fmt.Errorf("create dialog via Lua function call failed: %w", err)
	}

	return err
}

func (d *DialogService) List(ctx context.Context, firstUserID, secondUserID string) ([]models.Dialog, error) {
	dialogs := make([]models.Dialog, 0)

	ds, err := d.repo.GetBySecondary(spaceName, uint64(absHashText(firstUserID, secondUserID)))
	if err != nil {
		return nil, fmt.Errorf("batch get dialogs via Lua function call failed: %w", err)
	}

	for _, d := range ds {
		if len(d.([]any)) == 0 {
			continue
		}
		dialog := models.Dialog{
			From: d.([]any)[0].(string),
			To:   d.([]any)[1].(string),
			Text: d.([]any)[2].(string),
		}
		dialogs = append(dialogs, dialog)
	}
	return dialogs, nil
}

// compensation for SAGA pattern
func (d *DialogService) Delete(ctx context.Context, dialogID string) error {
	args := []any{
		dialogID,
	}

	_, err := d.repo.Delete("dialogs", args)
	if err != nil {
		return fmt.Errorf("delete dialog via Lua function call failed: %w", err)
	}

	return nil
}
