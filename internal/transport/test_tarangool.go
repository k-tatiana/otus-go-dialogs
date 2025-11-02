package transport

import (
	"strings"
	"testing"
	"time"
)

func TestGetTarantoolOpts(t *testing.T) {
	d := 1500 * time.Millisecond
	opts := GetTarantoolOpts(d)
	if opts.Timeout != d {
		t.Fatalf("expected Timeout %v, got %v", d, opts.Timeout)
	}
}

func TestInternalConfigContents(t *testing.T) {
	cfg := internalConfig()
	if len(cfg) == 0 {
		t.Fatal("internalConfig returned empty slice")
	}

	joined := strings.Join(cfg, "\n")
	if !strings.Contains(joined, "box.schema.space.create('dialogs'") {
		t.Fatalf("expected create space statement in config, got: %v", joined)
	}
	if !strings.Contains(joined, "create_index('primary'") {
		t.Fatalf("expected primary index creation in config, got: %v", joined)
	}
	if !strings.Contains(joined, "create_index('secondary'") {
		t.Fatalf("expected secondary index creation in config, got: %v", joined)
	}
}

func TestClose_NilConn(t *testing.T) {
	r := &TarantoolRepository{conn: nil}
	if err := r.Close(); err != nil {
		t.Fatalf("expected nil error when closing nil conn, got: %v", err)
	}
}

func TestInsert_ConnClosedError(t *testing.T) {
	r := &TarantoolRepository{conn: nil}
	_, err := r.Insert("any", nil)
	if err == nil {
		t.Fatal("expected error when inserting with closed connection, got nil")
	}
	if !strings.Contains(err.Error(), "tarantool connection is closed") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetBySecondary_ConnClosedError(t *testing.T) {
	r := &TarantoolRepository{conn: nil}
	_, err := r.GetBySecondary("dialogs", 123)
	if err == nil {
		t.Fatal("expected error when selecting with closed connection, got nil")
	}
	if !strings.Contains(err.Error(), "tarantool connection is closed") {
		t.Fatalf("unexpected error: %v", err)
	}
}
