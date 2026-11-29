package gmail

import (
	"context"
	"fmt"

	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"

	"github.com/ab36245/go-gapi/auth"
)

func New(auth *auth.Auth, options Options) (*Client, error) {
	var gservice *gmail.Service
	{
		http, err := auth.GetClient()
		if err != nil {
			return nil, err
		}

		ctx := context.Background()
		gservice, err = gmail.NewService(ctx, option.WithHTTPClient(http))
		if err != nil {
			return nil, fmt.Errorf("can't create gmail service: %w", err)
		}
	}

	var email string
	{
		req := gservice.Users.GetProfile("me")
		res, err := req.Do()
		if err != nil {
			return nil, fmt.Errorf("can't get profile: %w", err)
		}
		email = res.EmailAddress
	}
	fmt.Printf("email address is %q\n", email)

	var labels Labels
	{
		req := gservice.Users.Labels.List("me")
		res, err := req.Do()
		if err != nil {
			return nil, fmt.Errorf("can't get labels: %w", err)
		}

		for _, glabel := range res.Labels {
			labels = append(labels, Label{glabel})
		}
	}

	return &Client{
		gservice: gservice,
		email:    email,
		labels:   labels,
	}, nil
}

type Client struct {
	gservice *gmail.Service
	email    string
	labels   Labels
}
