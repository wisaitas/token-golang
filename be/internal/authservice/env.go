package authservice

var ENV struct {
	Server struct {
		Port string `env:"PORT" envDefault:"8080"`
	} `envPrefix:"SERVER_"`
	DB struct {
		Host     string `env:"HOST" envDefault:"localhost"`
		Port     string `env:"PORT" envDefault:"5432"`
		User     string `env:"USER" envDefault:"admin"`
		Password string `env:"PASSWORD" envDefault:"password"`
		Name     string `env:"NAME" envDefault:"auth-service"`
	} `envPrefix:"DB_"`
	JWT struct {
		Secret string `env:"SECRET" envDefault:"secret"`
	} `envPrefix:"JWT_"`
}
