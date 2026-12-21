package service

import (
	"context"
	"errors"
	"testing"
)

type stubPinger struct{ err error }

func (s stubPinger) Ping(context.Context) error { return s.err }

func TestHealthCheckOK(t *testing.T) {
	svc := NewHealth("zerohole", stubPinger{})
	got := svc.Check(context.Background())
	want := Health{Status: "ok", Service: "zerohole", DB: "ok"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestHealthCheckDegradedWhenDBDown(t *testing.T) {
	svc := NewHealth("zerohole", stubPinger{err: errors.New("boom")})
	got := svc.Check(context.Background())
	want := Health{Status: "degraded", Service: "zerohole", DB: "error"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
