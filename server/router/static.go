package router

import (
	"io/fs"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
)

// Static mounts the embedded SPA bundle: built assets, index.html, and the
// index.html fallback that keeps client-side routes working on refresh.
func Static(app *fiber.App, dist fs.FS) {
	app.Use(filesystem.New(filesystem.Config{
		Root:         http.FS(dist),
		Index:        "index.html",
		NotFoundFile: "index.html",
	}))
}
