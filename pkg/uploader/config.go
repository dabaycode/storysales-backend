package uploader

const (
	Groups = "groups/"
)

type Config struct {
	Region          string `yaml:"region"          env:"S3_REGION"`
	Bucket          string `yaml:"bucket"          env:"S3_BUCKET"`
	AccessKeyID     string `yaml:"accessKeyID"     env:"S3_ACCESS_KEY_ID"`
	SecretAccessKey string `yaml:"secretAccessKey" env:"S3_SECRET_ACCESS_KEY"`
	ImageKit        *ImageKitConfig
}

type ImageKitConfig struct {
	//	PrivateKey string `yaml:"privateKey" env:"IMAGEKIT_PRIVATE_KEY"`
	//	PublicKey  string `yaml:"publicKey"  env:"IMAGEKIT_PUBLIC_KEY"`
	//	URL        string `yaml:"url"        env:"IMAGEKIT_ENDPOINT_URL"`
	AppID string `yaml:"appID"      env:"IMAGEKIT_APP_ID"`
}

func NewDefaultConfig() *Config {
	return &Config{
		ImageKit: &ImageKitConfig{},
	}
}
