package config

import (
	"os"
	"time"

	"github.com/go-oidfed/lib"
	"github.com/go-oidfed/lib/jwx/keymanagement/kms"
	"github.com/pkg/errors"
	"github.com/zachmann/go-utils/duration"
	"gopkg.in/yaml.v3"

	"github.com/go-oidfed/gangway/internal/oidcconst"
)

var conf *Config

// Supported cache backends.
const (
	CacheTypeMemory = "memory"
	CacheTypeRedis  = "redis"
)

// Get returns the global config. It panics if MustLoadConfig was not called.
func Get() *Config {
	return conf
}

// Config holds the main gangway configuration.
type Config struct {
	Server     ServerConf     `yaml:"server"`
	Logging    LoggingConf    `yaml:"logging"`
	Cache      CacheConf      `yaml:"cache"`
	Federation FederationConf `yaml:"federation"`
	Signing    SigningConf    `yaml:"signing"`
}

// ServerConf holds the HTTP server configuration.
type ServerConf struct {
	Addr       string  `yaml:"addr"`
	BaseURL    string  `yaml:"base_url"`
	PathPrefix string  `yaml:"path_prefix"`
	TLS        TLSConf `yaml:"tls"`
}

// TLSConf holds TLS configuration for the server.
type TLSConf struct {
	Enabled bool   `yaml:"enabled"`
	Cert    string `yaml:"cert"`
	Key     string `yaml:"key"`
}

// LoggingConf holds logging configuration.
type LoggingConf struct {
	// Internal configures application-internal logging.
	Internal InternalLoggingConf `yaml:"internal"`
	// Access configures HTTP access logging.
	Access AccessLoggingConf `yaml:"access"`
}

// InternalLoggingConf configures application-internal logging.
type InternalLoggingConf struct {
	// Level sets the verbosity (trace, debug, info, warn, error, fatal, panic).
	Level string `yaml:"level"`
	// Dir is the directory for log files (created if missing); empty disables file logging.
	Dir string `yaml:"dir"`
	// StdErr enables logging to stderr.
	StdErr bool `yaml:"stderr"`
	// StdErrFormat selects the stderr output format: console | json.
	StdErrFormat string `yaml:"stderr_format"`
	// DirFormat selects the file output format: console | json.
	DirFormat string `yaml:"dir_format"`
}

// AccessLoggingConf configures HTTP access logging.
type AccessLoggingConf struct {
	// Dir is the directory for access log files (created if missing); empty disables file logging.
	Dir string `yaml:"dir"`
	// StdErr enables access logging to stderr.
	StdErr bool `yaml:"stderr"`
}

// CacheConf holds the cache configuration.
type CacheConf struct {
	Type        string                  `yaml:"type"` // memory | redis
	Redis       RedisConf               `yaml:"redis"`
	MaxLifetime duration.DurationOption `yaml:"max_lifetime"`
}

// RedisConf holds redis configuration.
type RedisConf struct {
	Addr     string `yaml:"addr"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// FederationConf holds the federation configuration.
type FederationConf struct {
	EntityID       string              `yaml:"entity_id"`
	AuthorityHints []string            `yaml:"authority_hints"`
	TrustAnchors   oidfed.TrustAnchors `yaml:"trust_anchors"`
	OPDiscovery    OPDiscoveryConf     `yaml:"op_discovery"`
}

// OPDiscoveryConf holds the OP discovery configuration.
type OPDiscoveryConf struct {
	UseEntityCollectionEndpoint bool                    `yaml:"use_entity_collection_endpoint"`
	UseResolveEndpoint          bool                    `yaml:"use_resolve_endpoint"`
	EntityCollectionInterval    duration.DurationOption `yaml:"entity_collection_interval"`
	RequiredOPTrustMarks        []string                `yaml:"required_op_trust_marks"`
	ExcludedOPs                 []string                `yaml:"excluded_ops"`
	OPAliases                   map[string]string       `yaml:"op_aliases"`
}

// SigningConf holds the signing/key configuration.
type SigningConf struct {
	KeyStorage string      `yaml:"key_storage"`
	Federation KeyTypeConf `yaml:"federation"`
	OIDC       KeyTypeConf `yaml:"oidc"`
}

// KeyTypeConf holds signing configuration for one key type.
type KeyTypeConf struct {
	Algs        []string              `yaml:"algs"`
	DefaultAlg  string                `yaml:"default_alg"`
	RSAKeyLen   int                   `yaml:"rsa_key_len"`
	KeyRotation kms.KeyRotationConfig `yaml:"key_rotation"`
}

// MustLoadConfig loads the config from the given path, applies defaults and
// validation, and stores it as the global config.
func MustLoadConfig(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(errors.Wrapf(err, "could not read config file '%s'", path))
	}
	conf = &Config{
		Server: ServerConf{
			Addr:       ":8080",
			PathPrefix: "/",
		},
		Logging: LoggingConf{
			Internal: InternalLoggingConf{
				Level:        "info",
				StdErr:       true,
				StdErrFormat: "console",
				DirFormat:    "json",
			},
		},
		Cache: CacheConf{
			Type: CacheTypeMemory,
		},
		Federation: FederationConf{
			OPDiscovery: OPDiscoveryConf{
				EntityCollectionInterval: duration.DurationOption(5 * time.Minute),
			},
		},
		Signing: SigningConf{
			Federation: KeyTypeConf{
				Algs:       []string{"ES512"},
				DefaultAlg: "ES512",
			},
			OIDC: KeyTypeConf{
				Algs:       []string{"ES512", "RS256"},
				DefaultAlg: "ES512",
			},
		},
	}
	if err = yaml.Unmarshal(data, conf); err != nil {
		panic(errors.Wrap(err, "could not parse config file"))
	}
	if err = conf.validate(); err != nil {
		panic(errors.Wrap(err, "invalid config"))
	}
}

func (c *Config) validate() error {
	if c.Server.BaseURL == "" {
		return errors.New("server.base_url must be given")
	}
	if c.Federation.EntityID == "" {
		c.Federation.EntityID = c.Server.BaseURL
	}
	if c.Federation.TrustAnchors == nil || len(c.Federation.TrustAnchors) == 0 {
		return errors.New("federation.trust_anchors must not be empty")
	}
	if c.Signing.KeyStorage == "" {
		return errors.New("signing.key_storage must be given")
	}
	if c.Signing.Federation.RSAKeyLen == 0 {
		c.Signing.Federation.RSAKeyLen = oidcconst.DefaultRSAKeyLen
	}
	if c.Signing.OIDC.RSAKeyLen == 0 {
		c.Signing.OIDC.RSAKeyLen = oidcconst.DefaultRSAKeyLen
	}
	for _, kt := range []KeyTypeConf{c.Signing.Federation, c.Signing.OIDC} {
		if kt.RSAKeyLen < 2048 {
			return errors.Errorf("signing.rsa_key_len must be at least 2048, got %d", kt.RSAKeyLen)
		}
	}
	switch c.Cache.Type {
	case CacheTypeMemory, CacheTypeRedis:
	default:
		return errors.Errorf("cache.type must be '%s' or '%s', got '%s'", CacheTypeMemory, CacheTypeRedis, c.Cache.Type)
	}
	if c.Cache.Type == CacheTypeRedis && c.Cache.Redis.Addr == "" {
		return errors.New("cache.redis.addr must be given when cache.type is 'redis'")
	}
	for name, format := range map[string]string{
		"logging.internal.stderr_format": c.Logging.Internal.StdErrFormat,
		"logging.internal.dir_format":    c.Logging.Internal.DirFormat,
	} {
		if format != "" && format != "console" && format != "json" {
			return errors.Errorf("%s must be 'console' or 'json', got '%s'", name, format)
		}
	}
	return nil
}
