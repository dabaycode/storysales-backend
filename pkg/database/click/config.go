package click

type Config struct {
	Database  string `yaml:"database"   env:"CLICKHOUSE_DATABASE"`
	Host      string `yaml:"host"       env:"CLICKHOUSE_HOST"`
	Port      int    `yaml:"port"       env:"CLICKHOUSE_PORT"`
	Debug     bool   `yaml:"debug"      env:"CLICKHOUSE_DEBUG"`
	BatchSize int64  `yaml:"batch_size" env:"CLICKHOUSE_BATCH_SIZE"`
}

func NewDefaultConfig() *Config {
	return &Config{}
}
