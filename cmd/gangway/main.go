package main

import (
	"flag"

	"github.com/redis/go-redis/v9"

	oidfed "github.com/go-oidfed/lib"
	"github.com/go-oidfed/lib/cache"
	"github.com/go-oidfed/lib/jwx"

	"github.com/go-oidfed/gangway/internal/config"
	"github.com/go-oidfed/gangway/internal/entity"
	"github.com/go-oidfed/gangway/internal/lh"
	"github.com/go-oidfed/gangway/internal/logger"
	"github.com/go-oidfed/gangway/internal/proxy"
	"github.com/go-oidfed/gangway/internal/registry"
	"github.com/go-oidfed/gangway/internal/signing"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to the config file")
	clientsPath := flag.String("clients", "clients.yaml", "path to the clients file")
	flag.Parse()

	config.MustLoadConfig(*configPath)
	cfg := config.Get()
	logger.Init(cfg.Logging)
	logger.InitAccessLogging(cfg.Logging.Access)

	clients, err := config.LoadClients(*clientsPath)
	if err != nil {
		logger.Fatal(err.Error())
	}

	if err = setupCache(cfg); err != nil {
		logger.Fatal(err.Error())
	}
	if cfg.Federation.OPDiscovery.UseResolveEndpoint {
		oidfed.DefaultMetadataResolver = oidfed.SmartRemoteMetadataResolver{}
	}

	signers, err := signing.New(cfg.Signing)
	if err != nil {
		logger.Fatal(err.Error())
	}

	entities, err := entity.NewManager(
		cfg.Server.BaseURL, signers, clients, cfg.Signing.OIDC.Algs, cfg.Signing.OIDC.DefaultAlg,
	)
	if err != nil {
		logger.Fatal(err.Error())
	}
	infos, err := entities.SubordinateInfos()
	if err != nil {
		logger.Fatal(err.Error())
	}

	lhEmbed, err := lh.New(cfg, infos)
	if err != nil {
		logger.Fatal(err.Error())
	}

	// After a client's federation keys rotate, re-seed the subordinate store and
	// invalidate the cached subordinate statements so OPs pick up the new keys.
	signers.SetFederationRotationHook(
		func(_ string, _ jwx.JWKS) {
			refreshed, err := entities.SubordinateInfos()
			if err != nil {
				logger.WithError(err).Error("could not rebuild subordinate infos after rotation")
				return
			}
			lhEmbed.Subordinates().Seed(refreshed)
			for _, c := range entities.All() {
				lhEmbed.ClearSubordinateCache(c.EntityID())
			}
		},
	)

	reg, err := registry.New(cfg)
	if err != nil {
		logger.Fatal(err.Error())
	}

	app, err := proxy.New(cfg, entities, reg, lhEmbed)
	if err != nil {
		logger.Fatal(err.Error())
	}
	if err = app.Start(); err != nil {
		logger.Fatal(err.Error())
	}
}

func setupCache(cfg *config.Config) error {
	if cfg.Cache.Type == config.CacheTypeRedis {
		return cache.UseRedisCache(&redis.Options{
			Addr:     cfg.Cache.Redis.Addr,
			Username: cfg.Cache.Redis.Username,
			Password: cfg.Cache.Redis.Password,
			DB:       cfg.Cache.Redis.DB,
		})
	}
	if cfg.Cache.MaxLifetime.Duration() > 0 {
		cache.SetMaxLifetime(cfg.Cache.MaxLifetime.Duration())
	}
	return nil
}
