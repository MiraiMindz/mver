package storage

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// Config represents the .mver/config.yaml structure
type Config struct {
	ProjectName       string   `yaml:"project_name"`        // The actual project name (e.g., "MyOS")
	Human             string   `yaml:"human"`               // Current HUMAN epoch (e.g., "catalina")
	AllHumans         []string `yaml:"all_humans,omitempty"` // Historical record of all HUMANs used
	DefaultTrack      string   `yaml:"default_track"`
	DefaultPrerelease string   `yaml:"default_prerelease"`
	ReservedWords     []string `yaml:"reserved_words,omitempty"`
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		ProjectName:       "",
		Human:             "",
		AllHumans:         []string{},
		DefaultTrack:      "main",
		DefaultPrerelease: "alpha",
		ReservedWords:     []string{},
	}
}

// NewConfig creates a new config with the specified project name and human epoch
func NewConfig(projectName, human string) *Config {
	config := DefaultConfig()
	config.ProjectName = projectName
	config.Human = human
	config.AllHumans = []string{human}
	return config
}

// AddHuman adds a new HUMAN epoch to the config and sets it as current
func (c *Config) AddHuman(human string) {
	c.Human = human

	// Add to AllHumans if not already present
	found := false
	for _, h := range c.AllHumans {
		if h == human {
			found = true
			break
		}
	}

	if !found {
		c.AllHumans = append(c.AllHumans, human)
	}
}

// LoadConfig loads the config from .mver/config.yaml
func LoadConfig() (*Config, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	exists, err := FileExists(configPath)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, fmt.Errorf("config file does not exist: %s (run 'mver init' first)", configPath)
	}

	data, err := ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}

// SaveConfig saves the config to .mver/config.yaml
func SaveConfig(config *Config) error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := WriteFile(configPath, data); err != nil {
		return err
	}

	return nil
}

// UpdateConfig updates specific fields in the config
func UpdateConfig(updates map[string]interface{}) error {
	config, err := LoadConfig()
	if err != nil {
		return err
	}

	if human, ok := updates["human"].(string); ok {
		config.Human = human
	}
	if track, ok := updates["default_track"].(string); ok {
		config.DefaultTrack = track
	}
	if prerelease, ok := updates["default_prerelease"].(string); ok {
		config.DefaultPrerelease = prerelease
	}
	if reserved, ok := updates["reserved_words"].([]string); ok {
		config.ReservedWords = reserved
	}

	return SaveConfig(config)
}

// Validate validates the config
func (c *Config) Validate() error {
	if c.ProjectName == "" {
		return fmt.Errorf("project_name field is required")
	}

	if c.Human == "" {
		return fmt.Errorf("human field is required")
	}

	if c.DefaultTrack == "" {
		c.DefaultTrack = "main"
	}

	if c.DefaultPrerelease == "" {
		c.DefaultPrerelease = "alpha"
	}

	// Validate prerelease value
	validPrerelease := map[string]bool{
		"alpha":  true,
		"beta":   true,
		"stable": true,
	}

	if !validPrerelease[c.DefaultPrerelease] {
		return fmt.Errorf("default_prerelease must be 'alpha', 'beta', or 'stable', got '%s'", c.DefaultPrerelease)
	}

	return nil
}

// String returns a string representation of the config
func (c *Config) String() string {
	return fmt.Sprintf("Project: %s, Current Epoch: %s, Default Track: %s, Default Prerelease: %s",
		c.ProjectName, c.Human, c.DefaultTrack, c.DefaultPrerelease)
}
