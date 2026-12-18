package proxy

import (
	"time"

	oidfed "github.com/go-oidfed/lib"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	fiberlogger "github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"github.com/go-oidfed/gangway/internal/config"
	"github.com/go-oidfed/gangway/internal/entity"
	"github.com/go-oidfed/gangway/internal/lh"
	"github.com/go-oidfed/gangway/internal/logger"
	"github.com/go-oidfed/gangway/internal/registry"
)

// App is the gangway HTTP application.
type App struct {
	cfg      *config.Config
	lh       *lh.Embed
	registry *registry.Registry
	entities *entity.Manager
	fiber    *fiber.App
}

var fiberConfig = fiber.Config{
	ReadTimeout:  10 * time.Second,
	WriteTimeout: 30 * time.Second,
	IdleTimeout:  150 * time.Second,
	ErrorHandler: handleError,
}

// New creates the gangway application and registers all routes.
func New(
	cfg *config.Config,
	entities *entity.Manager,
	registry *registry.Registry,
	lhEmbed *lh.Embed,
) (*App, error) {
	app := fiber.New(fiberConfig)
	app.Use(recover.New())
	app.Use(fiberlogger.New(fiberlogger.Config{
		Stream: logger.AccessWriter(),
	}))
	a := &App{
		cfg:      cfg,
		lh:       lhEmbed,
		registry: registry,
		entities: entities,
		fiber:    app,
	}
	a.registerRoutes()
	return a, nil
}

func (a *App) registerRoutes() {
	a.fiber.Get("/ops", a.handleOpsListHTML)
	a.fiber.Get("/ops.json", a.handleOpsListJSON)
	a.fiber.Get("/ops/:op/.well-known/openid-configuration", a.handleOPDiscovery)
	a.fiber.Get("/ops/:op/authorize", a.handleAuthorize)
	a.fiber.Post("/ops/:op/authorize", a.handleAuthorize)
	a.fiber.Post("/ops/:op/token", a.handleToken)
	a.fiber.Post("/ops/:op/device_authorization", a.handleDeviceAuthorization)
	a.fiber.Post("/ops/:op/par", a.handlePAR)

	a.fiber.Get("/clients/:cid/.well-known/openid-federation", a.handleClientEntityConfiguration)
	a.fiber.Get("/clients/:cid/oidc-jwks", a.handleClientOIDCJWKS)

	// The embedded Lighthouse serves all remaining federation endpoints
	// (entity configuration, fetch, listing). It is mounted as a catch-all so
	// gangway's more specific routes above take precedence.
	a.fiber.All("/*", adaptor.HTTPHandlerFunc(a.lh.Handler()))
}

// Start starts the HTTP server (with TLS if configured).
func (a *App) Start() error {
	if a.cfg.Server.TLS.Enabled {
		logger.Info("starting gangway with TLS enabled")
		return a.fiber.Listen(a.cfg.Server.Addr, fiber.ListenConfig{
			CertFile:    a.cfg.Server.TLS.Cert,
			CertKeyFile: a.cfg.Server.TLS.Key,
		})
	}
	logger.Infof("starting gangway on %s", a.cfg.Server.Addr)
	return a.fiber.Listen(a.cfg.Server.Addr, fiber.ListenConfig{ListenerNetwork: "tcp"})
}

func handleError(ctx fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	ctx.Status(code)
	return ctx.JSON(map[string]string{
		oauthErrorKey:            oidfed.ServerError,
		oauthErrorDescriptionKey: err.Error(),
	})
}
