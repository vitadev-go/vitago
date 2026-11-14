package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const DefaultFile = "vitago.json"

var titleIDPattern = regexp.MustCompile(`^[A-Z0-9]{9}$`)

type Config struct {
	Title       string   `json:"title"`
	TitleID     string   `json:"title_id"`
	Version     string   `json:"version"`
	Output      string   `json:"output"`
	Package     string   `json:"package"`
	BuildDir    string   `json:"build_dir"`
	Target      string   `json:"target"`
	TinyGo      string   `json:"tinygo,omitempty"`
	VitaSDK     string   `json:"vitasdk,omitempty"`
	Libraries   []string `json:"libraries,omitempty"`
	LinkerFlags []string `json:"linker_flags,omitempty"`
}

func Load(path string) (Config, string, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return Config{}, "", err
	}
	file, err := os.Open(absolutePath)
	if err != nil {
		return Config{}, "", err
	}
	defer file.Close()

	var config Config
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return Config{}, "", fmt.Errorf("parse %s: %w", path, err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			err = errors.New("multiple JSON values")
		}
		return Config{}, "", fmt.Errorf("parse %s: %w", path, err)
	}

	config.ApplyDefaults()
	if err := config.Validate(); err != nil {
		return Config{}, "", err
	}
	return config, filepath.Dir(absolutePath), nil
}

func (config *Config) ApplyDefaults() {
	if config.Version == "" {
		config.Version = "01.00"
	}
	if config.Output == "" {
		config.Output = "app"
	}
	if config.Package == "" {
		config.Package = "."
	}
	if config.BuildDir == "" {
		config.BuildDir = "build/vitago"
	}
	if config.Target == "" {
		config.Target = "vita"
	}
}

func (config Config) Validate() error {
	if config.Title == "" {
		return errors.New("vitago.json: title is required")
	}
	if !titleIDPattern.MatchString(config.TitleID) {
		return errors.New("vitago.json: title_id must be 9 uppercase letters or digits")
	}
	if config.Output == "." || config.Output == ".." || filepath.Base(config.Output) != config.Output {
		return errors.New("vitago.json: output must be a file name without a directory")
	}
	if config.Target == "" {
		return errors.New("vitago.json: target cannot be empty")
	}
	if filepath.IsAbs(config.BuildDir) {
		return errors.New("vitago.json: build_dir must be relative to the project")
	}
	cleanBuildDir, err := filepath.Rel(".", filepath.Clean(config.BuildDir))
	if err != nil || cleanBuildDir == "." || cleanBuildDir == ".." || strings.HasPrefix(cleanBuildDir, ".."+string(filepath.Separator)) {
		return errors.New("vitago.json: build_dir must stay inside the project")
	}
	for _, library := range config.Libraries {
		if library == "" || filepath.Base(library) != library || library[0] == '-' {
			return fmt.Errorf("vitago.json: invalid library name %q", library)
		}
	}
	return nil
}

func WriteStarter(path string) error {
	data := []byte(`{
  "title": "My Vita App",
  "title_id": "TGOS00001",
  "version": "01.00",
  "output": "app",
  "package": ".",
  "build_dir": "build/vitago",
  "target": "vita",
  "libraries": []
}
`)
	return os.WriteFile(path, data, 0o644)
}
