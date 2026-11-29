package drive

import (
	"context"
	"fmt"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"

	"github.com/ab36245/go-gapi/auth"
)

func New(auth *auth.Auth, options Options) (*Client, error) {
	var gservice *drive.Service
	{
		http, err := auth.GetClient()
		if err != nil {
			return nil, err
		}

		ctx := context.Background()
		gservice, err = drive.NewService(ctx, option.WithHTTPClient(http))
		if err != nil {
			return nil, fmt.Errorf("can't create drive service: %w", err)
		}
	}

	return &Client{
		gservice: gservice,
	}, nil
}

type Client struct {
	gservice *drive.Service
}
