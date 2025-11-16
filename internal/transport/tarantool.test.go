package transport

import (
	"fmt"

	trt "github.com/tarantool/go-tarantool/v2"
)

// Insert performs an insert operation within a transaction
func (r *TarantoolRepository) InsertTEST(functionName string, args []any) ([]any, error) {
	// Protect against concurrent Close() and use of the connection.
	r.mu.RLock()
	conn := r.conn
	r.mu.RUnlock()

	if conn == nil {
		return nil, fmt.Errorf("tarantool connection is closed")
	}

	// Begin transaction
	beginReq := trt.NewEvalRequest(`
		box.begin()
	`).Args([]interface{}{})

	fut := conn.Do(beginReq)
	_, err := fut.Get()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Execute insert request
	req := trt.NewInsertRequest(functionName).Tuple(args)
	fut = conn.Do(req)
	resp, err := fut.Get()
	if err != nil {
		// Rollback on insert error
		rollbackReq := trt.NewEvalRequest(`
			box.rollback()
		`).Args([]interface{}{})
		conn.Do(rollbackReq)
		return nil, fmt.Errorf("failed to insert: %w", err)
	}

	// Commit transaction
	commitReq := trt.NewEvalRequest(`
		box.commit()
	`).Args([]interface{}{})

	fut = conn.Do(commitReq)
	_, err = fut.Get()
	if err != nil {
		// Rollback on commit error
		rollbackReq := trt.NewEvalRequest(`
			box.rollback()
		`).Args([]interface{}{})
		conn.Do(rollbackReq)
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return resp, nil
}
