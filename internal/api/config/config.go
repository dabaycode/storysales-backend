package config

import (
	"time"

	"gitlab.com/softeamapps/storysdk-backend/pkg/database/click"
	"gitlab.com/softeamapps/storysdk-backend/pkg/database/mongodb"
	"gitlab.com/softeamapps/storysdk-backend/pkg/oauth"
	"gitlab.com/softeamapps/storysdk-backend/pkg/onesignal"
	"gitlab.com/softeamapps/storysdk-backend/pkg/uploader"
)

type Config struct {
	AppConfig       *AppConfig        `yaml:"app"          flag:"app_config"`
	HTTPConfig      *HTTPConfig       `yaml:"http"         flag:"http"`
	MongoConfig     *mongodb.Config   `yaml:"mongo"        flag:"mongo"`
	ClickConfig     *click.Config     `yaml:"click"        flag:"click"`
	AuthConfig      *AuthConfig       `yaml:"auth"         flag:"auth"`
	OAuthConfig     *oauth.Config     `yaml:"oauth"        flag:"oauth"`
	OneSignalConfig *onesignal.Config `yaml:"one_signal"   flag:"one_signal"`
	HasherConfig    *HasherConfig     `yaml:"hasher"       flag:"hasher"`
	S3Config        *uploader.Config  `yaml:"s3"           flag:"s3"`
	NewRelicConfig  *NewRelicConfig   `yaml:"new_relic"    flag:"new_relic"`
	StripeConfig    *StripeConfig     `yaml:"stripe"       flag:"stripe"`
}

type AppConfig struct {
	GinMode string `yaml:"gin_mode" env:"GIN_MODE"`
}

type HTTPConfig struct {
	Domain         string        `yaml:"domain"         env:"HTTP_DOMAIN"`
	Host           string        `yaml:"host"           env:"HTTP_HOST"`
	Port           string        `yaml:"port"           env:"HTTP_PORT"`
	ReadTimeout    time.Duration `yaml:"readTimeout"    env:"HTTP_READ_TIMEOUT"`
	WriteTimeout   time.Duration `yaml:"writeTimeout"   env:"HTTP_WRITE_TIMEOUT"`
	MaxHeaderBytes int           `yaml:"maxHeaderBytes" env:"HTTP_MAX_HEADER_BYTES"`
	DocsEnabled    bool          `yaml:"docs_enabled"   env:"ENABLE_DOCS"`
}

type AuthConfig struct {
	SigningKey      string        `yaml:"signing_key" env:"AUTH_SIGNING_KEY"`
	AuthTokenTTL    time.Duration `yaml:"auth_ttl"    env:"AUTH_TOKEN_TTL"`
	RefreshTokenTTL time.Duration `yaml:"refresh_ttl" env:"AUTH_REFRESH_TTL"`
}

type HasherConfig struct {
	Salt string `yaml:"salt" env:"HASHER_SALT"`
}

type NewRelicConfig struct {
	AppName string `yaml:"app_name" env:"NEW_RELIC_APP_NAME" default:"story-sdk"`
	ApiKey  string `yaml:"api_key"  env:"NEW_RELIC_API_KEY"`
}

type StripeConfig struct {
	SecretKey           string `yaml:"stripe_secret_key"         env:"STRIPE_SECRET_KEY"`
	SecretWebhook       string `yaml:"stripe_secret_webhook"     env:"STRIPE_SECRET_WEBHOOK"`
	SuccessURL          string `yaml:"success_url"               env:"STRIPE_SUCCESS_URL"`
	CancelURL           string `yaml:"cancel_url"                env:"STRIPE_CANCEL_URL"`
	UsageProductID      string `yaml:"stripe_usage_product_id"   env:"STRIPE_USAGE_PRODUCT_ID"`
	UnlimitedMauPriceID string `yaml:"stripe_unlimited_mau_price_id" env:"STRIPE_UNLIMITED_MAU_PRICE_ID"`
	DefaultLimit        uint64 `yaml:"stripe_default_limit"      env:"STRIPE_DEFAULT_MAU_LIMIT"`
}

func NewDefaultConfig() *Config {
	return &Config{
		AppConfig:       &AppConfig{},
		HTTPConfig:      &HTTPConfig{},
		AuthConfig:      &AuthConfig{},
		MongoConfig:     mongodb.NewDefaultConfig(),
		ClickConfig:     &click.Config{},
		OAuthConfig:     oauth.NewDefaultConfig(),
		OneSignalConfig: onesignal.NewConfig(),
		HasherConfig:    &HasherConfig{},
		S3Config:        uploader.NewDefaultConfig(),
		NewRelicConfig:  &NewRelicConfig{},
		StripeConfig:    &StripeConfig{},
	}
}
