// Package fiberadapter mounts a goweasy.Goweasy on a Fiber v3 app.
//
// The goweasy root package is built on net/http only; this package keeps the
// Fiber dependency out of consumers that do not use Fiber.
package fiberadapter

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"

	"github.com/kodingadventure/goweasy"
)

// RegisterRoutes serves gw.Handler() on app under gw.BasePath(): the API at
// <base>/api/* and the designer UI at <base>/*.
//
// Call it after SetBasePath and SetMaxBodySize, and register any auth
// middleware on app before calling it. To accept request bodies above
// 4 MiB, raise both SetMaxBodySize and fiber.Config.BodyLimit.
func RegisterRoutes(app *fiber.App, gw *goweasy.Goweasy) {
	h := adaptor.HTTPHandler(gw.Handler())
	app.All(gw.BasePath()+"/api/*", h)
	app.Get(gw.BasePath()+"/*", h)
}
