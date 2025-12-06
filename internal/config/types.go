package config

var AppConfig Config

type PersonaConfig struct {
	GitName   string `mapstructure:"git_name"`
	GitEmail  string `mapstructure:"git_email"`
	KdeTheme  string `mapstructure:"kde_theme"`
	Wallpaper string `mapstructure:"wallpaper"`
}

type PersonaManagement struct {
	CurrentPersona string                   `mapstructure:"current_persona"`
	Personas       map[string]PersonaConfig `mapstructure:"personas"`
}

type Config struct {
	PersonaManagement PersonaManagement `mapstructure:"persona_management"`
}
