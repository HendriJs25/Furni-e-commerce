package config

type Config struct {
	App App
}

func Load() *Config {
	return &Config{
		App: loadApp(),
	}
}

func (c *Config) Validate() error {
	if err := c.App.Validate(); err != nil {
		return err
	}
	return nil
}

func (c *Config) ServerAddress() string {
	return ":" + c.App.Port
}
