package auth

import (
	"fmt"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func configFromOptions(options Options) (*oauth2.Config, error) {
	if options.ConfigJson != "" {
		return configFromJson(options.ConfigJson, options.Scopes)
	}
	if options.ConfigFile != "" {
		return configFromFile(options.ConfigFile, options.Scopes)
	}
	return nil, fmt.Errorf("no configuration given")
}

func configFromFile(path string, scopes []string) (*oauth2.Config, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("can't read config file '%s': %w", path, err)
	}
	return configFromBytes(bytes, scopes)
}

func configFromJson(json string, scopes []string) (*oauth2.Config, error) {
	return configFromBytes([]byte(json), scopes)
}

func configFromBytes(bytes []byte, scopes []string) (*oauth2.Config, error) {
	// allscopes := append(scopes, "https://www.googleapis.com/auth/userinfo.email")
	allscopes := scopes
	config, err := google.ConfigFromJSON(bytes, allscopes...)
	if err != nil {
		return nil, fmt.Errorf("can't decode config: %w", err)
	}
	return config, nil
}
