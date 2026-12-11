package postgres

type Config struct {
	URL          string `env:"URL"`
	MaxOpenConns int32  `env:"MAX_OPEN_CONNS" envDefault:"10"`
}
