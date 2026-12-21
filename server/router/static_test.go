package router

import (
	"io"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/gofiber/fiber/v2"
)

func TestStaticServesBundleAndSPAFallback(t *testing.T) {
	app := fiber.New()
	Static(app, fstest.MapFS{
		"index.html":    {Data: []byte("<html>spa</html>")},
		"assets/app.js": {Data: []byte("js")},
	})

	cases := map[string]string{
		"/":              "<html>spa</html>",
		"/orders/42":     "<html>spa</html>",
		"/assets/app.js": "js",
	}
	for path, want := range cases {
		resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, path, nil))
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != fiber.StatusOK || string(body) != want {
			t.Fatalf("%s: %d %q, want 200 %q", path, resp.StatusCode, body, want)
		}
	}
}
