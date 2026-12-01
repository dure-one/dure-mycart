package routes

import (
	"io/fs"

	"github.com/gofiber/fiber/v3"

	swaggerdocs "github.com/dure-one/dure-mycart/docs/swagger"
	handlers "github.com/dure-one/dure-mycart/internal/handlers/public"
)

func RegisterSwagger(app *fiber.App) error {
	sub, err := fs.Sub(swaggerdocs.FS, ".")
	if err != nil {
		return err
	}
	app.Use("/_/swagger", setupSPAHandler(sub, func(string) bool { return false }, "/_/swagger"))

	app.Get("/openapi.json", handlers.OpenAPISpec)
	app.Get("/swagger.json", handlers.OpenAPISpec)
	app.Get("/.well-known/openapi.json", handlers.OpenAPISpec)
	app.Get("/.well-known/swagger.json", handlers.OpenAPISpec)

	return nil
}
