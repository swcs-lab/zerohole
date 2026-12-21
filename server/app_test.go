package server

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gofiber/fiber/v2"
	"github.com/swcs/swcs-zerohole/server/config"
	"github.com/swcs/swcs-zerohole/server/repository"
	"github.com/swcs/swcs-zerohole/server/service"
)

func newTestApp(t *testing.T) *fiber.App {
	t.Helper()
	db, err := repository.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	dist := fstest.MapFS{
		"index.html":    {Data: []byte("<html>spa</html>")},
		"assets/app.js": {Data: []byte("console.log('ok')")},
	}
	return New(config.Config{ServiceName: "zerohole"}, dist, db)
}

func get(t *testing.T, app *fiber.App, path string) (int, string) {
	t.Helper()
	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, path, nil))
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func TestHealthRoute(t *testing.T) {
	app := newTestApp(t)
	code, body := get(t, app, "/api/health")
	if code != fiber.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	var got service.Health
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
	if got.Status != "ok" || got.DB != "ok" {
		t.Fatalf("unexpected health: %+v", got)
	}
}

func TestUnknownAPIRouteIsJSON404(t *testing.T) {
	app := newTestApp(t)
	code, body := get(t, app, "/api/nope")
	if code != fiber.StatusNotFound {
		t.Fatalf("status = %d, want 404", code)
	}
	if !strings.Contains(body, `"error":"not found"`) {
		t.Fatalf("unexpected body: %s", body)
	}
}

func TestStaticAsset(t *testing.T) {
	app := newTestApp(t)
	code, body := get(t, app, "/assets/app.js")
	if code != fiber.StatusOK || body != "console.log('ok')" {
		t.Fatalf("asset: %d %q", code, body)
	}
}

func TestSPAFallback(t *testing.T) {
	app := newTestApp(t)
	for _, p := range []string{"/", "/orders/123"} {
		code, body := get(t, app, p)
		if code != fiber.StatusOK || !strings.Contains(body, "spa") {
			t.Fatalf("%s: %d %q", p, code, body)
		}
	}
}
