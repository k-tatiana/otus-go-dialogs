package services

import (
	"context"
	"fmt"
	"hash/fnv"
	"strings"
	"time"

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
}

type DialogService struct {
	repo Repo
}

func NewDialogService(repo Repo) *DialogService {
	return &DialogService{repo: repo}
}

func (d *DialogService) Send(ctx context.Context, fromUserID, toUserID string, message string) error {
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
