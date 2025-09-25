package rest

const (
	// DevMode means development mode.
	DevMode = "dev"
	// ProdMode means production mode.
	ProdMode = "prod"
)

type Config struct {
	Name string
	Mode string
	Host string
	Port int
}
