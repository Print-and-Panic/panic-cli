package config

var AppConfig Config

type PersonaConfig struct {
	GitName      string `mapstructure:"git_name"`
	GitEmail     string `mapstructure:"git_email"`
	KdeTheme     string `mapstructure:"kde_theme"`
	Wallpaper    string `mapstructure:"wallpaper"`
	StudioPreset string `mapstructure:"studio_preset"`
}

type PersonaManagement struct {
	CurrentPersona string                   `mapstructure:"current_persona"`
	Personas       map[string]PersonaConfig `mapstructure:"personas"`
}

type SoftwareConfig struct {
	Path string `mapstructure:"path"`
}

type AIConfig struct {
	Gemini struct {
		APIKey string `mapstructure:"api_key"`
	} `mapstructure:"gemini"`
}

type Config struct {
	PersonaManagement PersonaManagement         `mapstructure:"persona_management"`
	Software          map[string]SoftwareConfig `mapstructure:"software"`
	AI                AIConfig                  `mapstructure:"ai"`
}
