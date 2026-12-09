package config

import (
	"errors"
	"flag"
	"strings"
)

type Config struct {
	Application
	Diagnostics
	Upload
	Project
	Read
	User
	Parser
	DB
	Mailer
	Background
	Session
	Reset
	Billing
}

func Load() Config {

	var cfg Config

	cfg.loadApplication()
	cfg.loadDiagnostics()
	cfg.loadUpload()
	cfg.loadProject()
	cfg.loadRead()
	cfg.loadUser()
	cfg.loadParser()
	cfg.loadDB()
	cfg.loadMailer()
	cfg.loadBackground()
	cfg.loadSession()
	cfg.loadReset()
	cfg.loadBilling()

	flag.Parse()

	cfg.fillSecretKey()
	cfg.fillBilling()
	cfg.fillInternalUsers()

	return cfg
}

func (cfg *Config) Validate() error {
	if err := cfg.Billing.validate(); err != nil {
		return err
	}
	if cfg.internalProblem != nil {
		return cfg.internalProblem
	}

	switch {
	case cfg.AppEnv != "prod":
		return nil
	case cfg.AppProxies < 1:
		return errors.New("prod started with 0 proxies")
	case len(cfg.SessionSecretKey) < MinSecretKeyLength:
		return errors.New("prod started without SECRET_KEY")
	case cfg.AppBaseURL == "" ||
		strings.Contains(cfg.AppBaseURL, "localhost") ||
		strings.Contains(cfg.AppBaseURL, "127.0.0.1"):
		return errors.New("prod server started with empty or localhost base url")
	case !strings.HasPrefix(cfg.AppBaseURL, "https://"):
		return errors.New("prod server started with a base url that is not https")
	case cfg.DiagAddr == "" ||
		(!strings.Contains(cfg.DiagAddr, "localhost") && !strings.Contains(cfg.DiagAddr, "127.0.0.1")) ||
		strings.Contains(cfg.DiagAddr, "4000") ||
		strings.Contains(cfg.DiagAddr, "5432") ||
		strings.Contains(cfg.DiagAddr, "8080"):
		return errors.New("prod diagnostic server must listen on loopback, and not on 4000, 5432 or 8080")
	default:
		return nil
	}
}
