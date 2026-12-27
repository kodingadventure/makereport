// Package fiberadapter mounts a makereport.Engine on a Fiber v3 app.
//
// The makereport root package is built on net/http only; this package keeps the
// Fiber dependency out of consumers that do not use Fiber.
package fiberadapter

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"

	"github.com/kodingadventure/makereport"
)

// RegisterRoutes serves engine.Handler() on app under engine.BasePath(): the API at
// <base>/api/* and the designer UI at <base>/*.
//
// Call it after SetBasePath and SetMaxBodySize, and register any auth
// middleware on app before calling it. To accept request bodies above
// 4 MiB, raise both SetMaxBodySize and fiber.Config.BodyLimit.
func RegisterRoutes(app *fiber.App, engine *makereport.Engine) {
	h := adaptor.HTTPHandler(engine.Handler())
	app.All(engine.BasePath()+"/api/*", h)
	app.Get(engine.BasePath()+"/*", h)
}
