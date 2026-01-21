package transport

import (
	"context"
	"fmt"
	"sync"
	"time"

	trt "github.com/tarantool/go-tarantool/v2"
)

type TarantoolRepository struct {
	conn *trt.Connection
	mu   sync.RWMutex
}

func GetTarantoolOpts(timeout time.Duration) trt.Opts {
	return trt.Opts{
		Timeout: timeout,
	}
}

func NewTarantoolRepository(ctx context.Context, host, port, user, pwd string, opts trt.Opts) (*TarantoolRepository, error) {
	var tErr error
	dialer := trt.NetDialer{
		Address:  host + ":" + port,
		User:     user,
		Password: pwd,
	}

	conn, err := trt.Connect(ctx, dialer, opts)
	if err != nil {
		tErr = fmt.Errorf("failed to connect tarantool: %w", err)
	}

	// Проверка подключения
	_, err = conn.Ping()
	if err != nil {
		tErr = fmt.Errorf("failed to connect to tarantool: %w", err)
	}

	err = initSpace(conn, internalConfig())
	if err != nil {
		tErr = fmt.Errorf("failed to connect to tarantool: %w", err)
	}

	return &TarantoolRepository{conn: conn}, tErr
}

func internalConfig() []string {
	// Создание пространства users
	createSpace := `
        box.schema.space.create('dialogs', {
            if_not_exists = true,
            format = {
                {name = 'from_user_id', type = 'string'},
				{name = 'to_user_id', type = 'string'},
                {name = 'message', type = 'string'},
                {name = 'created_at', type = 'datetime'},
				{name = 'user_pair_hash', type = 'unsigned'},
				{name = 'dialog_id', type = 'string'}
            }
        })`

	// Create a primary index (unique by default)
	createPrimaryIndex := `
		box.space.dialogs:create_index('primary', {
			parts = { 'dialog_id' },
			type = 'TREE',
			unique = true
		})`

	// Создание индекса по user_pair_hash
	createFromUserIndex := `
        box.space.dialogs:create_index('secondary', {
            if_not_exists = true,
            parts = {'user_pair_hash'},
			type = 'TREE',
			unique = false
        })
	`

	return []string{createSpace, createPrimaryIndex, createFromUserIndex}
}

func initSpace(conn *trt.Connection, queries []string) error {
	for _, query := range queries {
		_, err := conn.Eval(query, []interface{}{})
		if err != nil {
			return fmt.Errorf("failed to execute query %s: %w", query, err)
		}
	}
	return nil
}

// Вызов Lua функций
func (r *TarantoolRepository) Insert(functionName string, args []any) ([]any, error) {
	req := trt.NewInsertRequest(functionName).Tuple(args)

	// Protect against concurrent Close() and use of the connection.
	r.mu.RLock()
	conn := r.conn
	r.mu.RUnlock()

	if conn == nil {
		return nil, fmt.Errorf("tarantool connection is closed")
	}

	fut := conn.Do(req)
	resp, err := fut.Get()
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// Пакетные операции
func (r *TarantoolRepository) GetBySecondary(spaceName string, whereClause uint64) ([]any, error) {
	op := trt.NewSelectRequest(spaceName).
		Index("secondary").
		Key([]interface{}{whereClause}).
		Iterator(trt.IterEq)

	r.mu.RLock()
	conn := r.conn
	r.mu.RUnlock()

	if conn == nil {
		return nil, fmt.Errorf("tarantool connection is closed")
	}

	fut := conn.Do(op)
	resp, err := fut.Get()
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// Close closes the underlying tarantool connection and makes the repository unusable
// until a new connection is created. It is safe to call concurrently with operations.
func (r *TarantoolRepository) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.conn == nil {
		return nil
	}
	err := r.conn.Close()
	r.conn = nil
	return err
}

func (r *TarantoolRepository) Delete(functionName string, args []any) ([]any, error) {
	req := trt.NewDeleteRequest(functionName).Key(args)

	// Protect against concurrent Close() and use of the connection.
	r.mu.RLock()
	conn := r.conn
	r.mu.RUnlock()

	if conn == nil {
		return nil, fmt.Errorf("tarantool connection is closed")
	}

	fut := conn.Do(req)
	resp, err := fut.Get()
	if err != nil {
		return nil, err
	}
	return resp, nil
}
