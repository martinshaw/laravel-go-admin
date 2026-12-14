package admin

// Config is applied by admin.New hooks after environment defaults.
type Config struct {
	Panels []*Panel
}

func defaultConfig() Config {
	return Config{}
}
