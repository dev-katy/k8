package servecommand

type Config struct {
	HTTPAddr string
	MySQLDSN string
}

func NewConfig() *Config {
	return &Config{}
}
