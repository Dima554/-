package clients

import (
	"time"

	"github.com/spf13/viper"
)

type ClientConfig struct {
	Timeout         time.Duration
	MaxIdleConns    int
	IdleConnTimeout time.Duration
	TLSSkipVerify   bool
	Proxy           string
}

// loadConfig merges default and service-specific configs
func loadConfig(serviceName string) ClientConfig {
	prefixDefault := "client.default"
	prefixService := "client." + serviceName

	cfg := ClientConfig{
		Timeout:         viper.GetDuration(prefixDefault + ".timeout"),
		MaxIdleConns:    viper.GetInt(prefixDefault + ".max_idle_conns"),
		IdleConnTimeout: viper.GetDuration(prefixDefault + ".idle_conn_timeout"),
		TLSSkipVerify:   viper.GetBool(prefixDefault + ".tls_insecure_skip_verify"),
		Proxy:           viper.GetString(prefixDefault + ".proxy"),
	}

	// Override defaults with service-specific values IF they exist
	if viper.IsSet(prefixService + ".timeout") {
		cfg.Timeout = viper.GetDuration(prefixService + ".timeout")
	}
	if viper.IsSet(prefixService + ".max_idle_conns") {
		cfg.MaxIdleConns = viper.GetInt(prefixService + ".max_idle_conns")
	}
	if viper.IsSet(prefixService + ".idle_conn_timeout") {
		cfg.IdleConnTimeout = viper.GetDuration(prefixService + ".idle_conn_timeout")
	}
	if viper.IsSet(prefixService + ".tls_insecure_skip_verify") {
		cfg.TLSSkipVerify = viper.GetBool(prefixService + ".tls_insecure_skip_verify")
	}
	if viper.IsSet(prefixService + ".proxy") {
		cfg.Proxy = viper.GetString(prefixService + ".proxy")
	}

	return cfg
}
