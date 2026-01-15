package oauth

type Config struct {
	Google    *GoogleOAuthConfig
	Microsoft *MicrosoftOAuthConfig
}

type GoogleOAuthConfig struct {
	ClientID    string `yaml:"google_client_id" json:"google_client_id" env:"GOOGLE_CLIENT_ID"`
	SecretID    string `yaml:"google_secret_id" json:"google_secret_id" env:"GOOGLE_SECRET_ID"`
	RedirectURL string `yaml:"redirect_url"     json:"redirect_url"     env:"GOOGLE_REDIRECT_URL"`
}

type MicrosoftOAuthConfig struct {
	ClientID    string `yaml:"microsoft_client_id" json:"microsoft_client_id" env:"MICROSOFT_CLIENT_ID"`
	SecretID    string `yaml:"microsoft_secret_id" json:"microsoft_secret_id" env:"MICROSOFT_SECRET_ID"`
	TenantID    string `yaml:"tenant_id"          json:"tenant_id"            env:"MICROSOFT_TENANT_ID"`
	RedirectURL string `yaml:"redirect_url"        json:"redirect_url"        env:"MICROSOFT_REDIRECT_URL"`
}

func NewDefaultConfig() *Config {
	return &Config{
		Google:    &GoogleOAuthConfig{},
		Microsoft: &MicrosoftOAuthConfig{},
	}
}
