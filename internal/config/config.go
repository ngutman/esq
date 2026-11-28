package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type File struct {
	DefaultProfile string             `yaml:"default_profile"`
	Profiles       map[string]Profile `yaml:"profiles"`
}

type Profile struct {
	Engine       string            `yaml:"engine"`
	Endpoint     string            `yaml:"endpoint"`
	DashboardURL string            `yaml:"dashboard_url,omitempty"`
	Auth         Auth              `yaml:"auth"`
	Defaults     Defaults          `yaml:"defaults"`
	Targets      map[string]Target `yaml:"targets"`
}

type Auth struct {
	Type           string `yaml:"type"`
	Username       string `yaml:"username,omitempty"`
	Password       string `yaml:"password,omitempty"`
	Token          string `yaml:"token,omitempty"`
	APIKey         string `yaml:"api_key,omitempty"`
	HeaderName     string `yaml:"header_name,omitempty"`
	HeaderValue    string `yaml:"header_value,omitempty"`
	UsernameEnv    string `yaml:"username_env,omitempty"`
	PasswordEnv    string `yaml:"password_env,omitempty"`
	TokenEnv       string `yaml:"token_env,omitempty"`
	APIKeyEnv      string `yaml:"api_key_env,omitempty"`
	HeaderValueEnv string `yaml:"header_value_env,omitempty"`
}

const redactedValue = "[redacted]"

func (a Auth) Redacted() Auth {
	if a.Password != "" {
		a.Password = redactedValue
	}
	if a.Token != "" {
		a.Token = redactedValue
	}
	if a.APIKey != "" {
		a.APIKey = redactedValue
	}
	if a.HeaderValue != "" {
		a.HeaderValue = redactedValue
	}
	return a
}

func (p Profile) Redacted() Profile {
	p.Auth = p.Auth.Redacted()
	return p
}

type Defaults struct {
	IndexPatterns []string `yaml:"index_patterns"`
	TimeField     string   `yaml:"time_field"`
	MessageFields []string `yaml:"message_fields"`
	LevelFields   []string `yaml:"level_fields"`
	PodFields     []string `yaml:"pod_fields"`
	Columns       []string `yaml:"columns"`
}

type Target struct {
	IndexPatterns []string `yaml:"index_patterns"`
	TimeField     string   `yaml:"time_field,omitempty"`
	Columns       []string `yaml:"columns,omitempty"`
	Query         string   `yaml:"query,omitempty"`
}

type SelectedProfile struct {
	Name    string
	Profile Profile
}

var errMultipleProfiles = errors.New("multiple profiles configured; pass --profile or set default_profile")

func ConfigPath() (string, error) {
	if explicit := strings.TrimSpace(os.Getenv("ESQ_CONFIG")); explicit != "" {
		return explicit, nil
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	return filepath.Join(configDir, "esq", "config.yaml"), nil
}

func ReadConfig() (File, string, error) {
	path, err := ConfigPath()
	if err != nil {
		return File{}, "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return File{}, path, nil
		}
		return File{}, path, fmt.Errorf("read config: %w", err)
	}
	var cfg File
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return File{}, path, fmt.Errorf("parse config: %w", err)
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string]Profile{}
	}
	return cfg, path, nil
}

func ResolveSelectedProfile(cfg File, name string) (SelectedProfile, error) {
	name = strings.TrimSpace(name)
	if name != "" {
		profile, ok := cfg.Profiles[name]
		if !ok {
			return SelectedProfile{}, fmt.Errorf("profile %q not found", name)
		}
		return SelectedProfile{Name: name, Profile: normalizeProfile(profile)}, nil
	}
	if defaultName := strings.TrimSpace(cfg.DefaultProfile); defaultName != "" {
		profile, ok := cfg.Profiles[defaultName]
		if !ok {
			return SelectedProfile{}, fmt.Errorf("default_profile %q not found", defaultName)
		}
		return SelectedProfile{Name: defaultName, Profile: normalizeProfile(profile)}, nil
	}
	if len(cfg.Profiles) == 1 {
		for profileName, profile := range cfg.Profiles {
			return SelectedProfile{Name: profileName, Profile: normalizeProfile(profile)}, nil
		}
	}
	if len(cfg.Profiles) > 1 {
		return SelectedProfile{}, errMultipleProfiles
	}
	return SelectedProfile{}, nil
}

func normalizeProfile(profile Profile) Profile {
	if strings.TrimSpace(profile.Engine) == "" {
		profile.Engine = "auto"
	}
	if strings.TrimSpace(profile.Defaults.TimeField) == "" {
		profile.Defaults.TimeField = "@timestamp"
	}
	if len(profile.Defaults.MessageFields) == 0 {
		profile.Defaults.MessageFields = []string{"message", "fields.message", "msg", "log"}
	}
	if len(profile.Defaults.LevelFields) == 0 {
		profile.Defaults.LevelFields = []string{"level", "levelname", "severity"}
	}
	return profile
}

func ConfigExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func ResolveEndpoint(explicit string, selected SelectedProfile) string {
	if value := strings.TrimSpace(explicit); value != "" {
		return value
	}
	for _, envName := range []string{"ESQ_ENDPOINT", "OPENSEARCH_ENDPOINT", "ELASTICSEARCH_ENDPOINT"} {
		if value := strings.TrimSpace(os.Getenv(envName)); value != "" {
			return value
		}
	}
	return strings.TrimSpace(selected.Profile.Endpoint)
}

func ResolveTarget(selected SelectedProfile, name string) (Target, bool) {
	if strings.TrimSpace(name) == "" {
		return Target{}, false
	}
	target, ok := selected.Profile.Targets[name]
	return target, ok
}

func firstEnv(names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}

func ResolveAuth(selected SelectedProfile) Auth {
	auth := selected.Profile.Auth
	if auth.Username == "" && auth.UsernameEnv != "" {
		auth.Username = os.Getenv(auth.UsernameEnv)
	}
	if auth.Password == "" && auth.PasswordEnv != "" {
		auth.Password = os.Getenv(auth.PasswordEnv)
	}
	if auth.Token == "" && auth.TokenEnv != "" {
		auth.Token = os.Getenv(auth.TokenEnv)
	}
	if auth.APIKey == "" && auth.APIKeyEnv != "" {
		auth.APIKey = os.Getenv(auth.APIKeyEnv)
	}
	if auth.HeaderValue == "" && auth.HeaderValueEnv != "" {
		auth.HeaderValue = os.Getenv(auth.HeaderValueEnv)
	}
	if auth.Username == "" {
		auth.Username = firstEnv("ESQ_USERNAME", "OPENSEARCH_USERNAME", "ELASTICSEARCH_USERNAME")
	}
	if auth.Password == "" {
		auth.Password = firstEnv("ESQ_PASSWORD", "OPENSEARCH_PASSWORD", "ELASTICSEARCH_PASSWORD")
	}
	if auth.Token == "" {
		auth.Token = firstEnv("ESQ_TOKEN", "OPENSEARCH_TOKEN", "ELASTICSEARCH_TOKEN")
	}
	if auth.APIKey == "" {
		auth.APIKey = firstEnv("ESQ_API_KEY", "OPENSEARCH_API_KEY", "ELASTICSEARCH_API_KEY")
	}
	if auth.Type == "" {
		if auth.Username != "" && auth.Password != "" {
			auth.Type = "basic"
		} else if auth.Token != "" {
			auth.Type = "bearer"
		} else if auth.APIKey != "" {
			auth.Type = "api_key"
		} else if auth.HeaderName != "" || auth.HeaderValue != "" {
			auth.Type = "header"
		}
	}
	return auth
}
