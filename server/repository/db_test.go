package repository

import (
	"context"
	"path/filepath"
	"testing"
)

func TestOpenPingsAndClose(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := db.Ping(context.Background()); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

func TestOpenInvalidPath(t *testing.T) {
	if db, err := Open("file:/nonexistent-dir-xyz/test.db?mode=ro"); err == nil {
		db.Close()
		t.Fatal("expected error for unopenable database")
	}
}

func TestPingAfterCloseFails(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	db.Close()
	if err := db.Ping(context.Background()); err == nil {
		t.Fatal("expected ping error after close")
	}
}
