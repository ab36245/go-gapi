package auth

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	goauth2 "google.golang.org/api/oauth2/v1"
	"google.golang.org/api/option"
)

func FromFile(path string) (*Auth, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("can't read config file '%s': %w", path, err)
	}
	return fromBytes(bytes)
}

func FromJson(json string) (*Auth, error) {
	return fromBytes([]byte(json))
}

type Auth struct {
	config    *oauth2.Config
	token     *oauth2.Token
	tokenFile string
}

func (a *Auth) GetClient() (*http.Client, error) {
	token, err := a.GetToken()
	if err != nil {
		return nil, err
	}
	client := a.config.Client(context.Background(), token)
	return client, nil
}

func (a *Auth) GetId() (string, error) {
	client, err := a.GetClient()
	if err != nil {
		return "", err
	}

	ctx := context.Background()
	service, err := goauth2.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return "", fmt.Errorf("can't create oauth2 service: %w", err)
	}
	req := service.Userinfo.V2.Me.Get()
	res, err := req.Do()
	if err != nil {
		return "", fmt.Errorf("can't get userinfo: %w", err)
	}
	return res.Email, nil
}

func (a *Auth) GetToken() (*oauth2.Token, error) {
	if a.token != nil && a.token.Valid() {
		return a.token, nil
	}
	if a.token == nil && a.tokenFile != "" {
		token, err := tokenLoad(a.tokenFile)
		if err != nil {
			return nil, err
		}
		a.token = token
		if token.Valid() {
			return token, nil
		}
	}
	if a.token == nil {
		token, err := tokenCreate(a.config)
		if err != nil {
			return nil, err
		}
		a.token = token
	} else {
		token, err := tokenRefresh(a.config, a.token)
		if err != nil {
			return nil, err
		}
		a.token = token
	}
	if a.tokenFile != "" {
		if err := tokenSave(a.tokenFile, a.token); err != nil {
			return nil, err
		}
	}
	return a.token, nil
}

func (a *Auth) SetKey(env string) error {
	secret := os.Getenv(env)
	if secret == "" {
		return fmt.Errorf("environment variable %s is not set", env)
	}
	a.config.ClientSecret = secret
	return nil
}

func (a *Auth) SetScopes(scopes ...string) {
	a.config.Scopes = append(scopes,
		"https://www.googleapis.com/auth/userinfo.email",
	)
}

func (a *Auth) SetSecret(secret string) {
	a.config.ClientSecret = secret
}

func (a *Auth) SetTokenFile(path string) {
	a.tokenFile = path
}

func fromBytes(bytes []byte) (*Auth, error) {
	config, err := google.ConfigFromJSON(bytes)
	if err != nil {
		return nil, fmt.Errorf("can't decode config: %w", err)
	}
	return &Auth{
		config: config,
	}, nil
}
