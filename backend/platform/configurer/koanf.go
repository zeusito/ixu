package configurer

import (
	"os"
	"strings"

	"backend/platform/terrors"

	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Configurations struct {
	Server   ServerConfigurations   `koanf:"server"`
	Database DatabaseConfigurations `koanf:"database"`
	Iam      IamConfigurations      `koanf:"iam"`
	Email    EmailConfigurations    `koanf:"email"`
}

type ServerConfigurations struct {
	Port string `koanf:"port"`
}

type DatabaseConfigurations struct {
	Enabled    bool   `koanf:"enabled"`
	URL        string `koanf:"url"`
	Host       string `koanf:"host"`
	Port       int    `koanf:"port"`
	DbName     string `koanf:"db-name"`
	Username   string `koanf:"user"`
	Password   string `koanf:"password"`
	SSLMode    string `koanf:"ssl-mode"`
	PoolSize   int    `koanf:"pool-size"`
	LogQueries bool   `koanf:"log-queries"`
}

type IamConfigurations struct {
	DevMode    bool   `koanf:"dev-mode"`
	BaseURL    string `koanf:"base-url"`
	HmacSecret string `koanf:"hmac-secret"`
}

type EmailConfigurations struct {
	Enabled         bool   `koanf:"enabled"`
	From            string `koanf:"from"`
	APIKey          string `koanf:"api-key"`
	OtpTemplate     string `koanf:"otp-template"`
	InviteTemplate  string `koanf:"invite-template"`
	WelcomeTemplate string `koanf:"welcome-template"`
}

// LoadConfigurations Loads configurations depending upon the environment
func LoadConfigurations(path string) (*Configurations, error) {
	k := koanf.New(".")
	if _, err := os.Stat(path); err == nil {
		if err := k.Load(file.Provider(path), toml.Parser()); err != nil {
			return nil, terrors.ErrOperationFailed().Domain("koanf").Code("load_error").Wrapf(err, "failed to load configurations")
		}
	} else if !os.IsNotExist(err) {
		return nil, terrors.ErrOperationFailed().Domain("koanf").Code("load_error").Wrapf(err, "failed to inspect configuration file")
	}

	// Searches for env variables and will transform them into koanf format
	// e.g. SERVER_PORT variable will be server.port: value
	err := k.Load(env.Provider("", ".", func(s string) string {
		parts := strings.Split(strings.ToLower(s), "_")
		if len(parts) == 1 {
			return parts[0]
		}
		return parts[0] + "." + strings.Join(parts[1:], "-")
	}), nil)
	if err != nil {
		return nil, terrors.ErrOperationFailed().Domain("koanf").Code("load_error").Wrapf(err, "failed to load environment variables")
	}

	var configuration Configurations

	err = k.Unmarshal("", &configuration)
	if err != nil {
		return nil, terrors.ErrOperationFailed().Domain("koanf").Code("unmarshal_error").Wrapf(err, "failed to unmarshal configurations")
	}

	return &configuration, nil
}
