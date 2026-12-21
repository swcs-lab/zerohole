package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/swcs/swcs-zerohole/server/service"
)

type stubChecker struct{ health service.Health }

func (s stubChecker) Check(context.Context) service.Health { return s.health }

func TestHealthHandler(t *testing.T) {
	app := fiber.New()
	h := NewHealthHandler(stubChecker{health: service.Health{Status: "ok", Service: "zerohole", DB: "ok"}})
	app.Get("/api/health", h.Check)

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/api/health", nil))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	var got service.Health
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Status != "ok" || got.DB != "ok" || got.Service != "zerohole" {
		t.Fatalf("unexpected body: %+v", got)
	}
}
