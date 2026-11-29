package gmail

import (
	"encoding/base64"
	"fmt"

	"google.golang.org/api/gmail/v1"
)

func (c *Client) Raw(id string) ([]byte, error) {
	var encoded string
	{
		var gmessage *gmail.Message
		req := c.gservice.Users.Messages.Get("me", id)
		req.Format("RAW")
		var err error
		gmessage, err = req.Do()
		if err != nil {
			return nil, fmt.Errorf("message %s: can't get message: %w", id, err)
		}
		encoded = gmessage.Raw
	}

	var decoded []byte
	{
		var err error
		decoded, err = base64.URLEncoding.DecodeString(encoded)
		if err != nil {
			return nil, fmt.Errorf("message %s: can't decode: %w", id, err)
		}
	}
	return decoded, nil
}

func (c *Client) Raw64(id string) (string, error) {
	var encoded string
	{
		var gmessage *gmail.Message
		req := c.gservice.Users.Messages.Get("me", id)
		req.Format("RAW")
		var err error
		gmessage, err = req.Do()
		if err != nil {
			return "", fmt.Errorf("message %s: can't get message: %w", id, err)
		}
		encoded = gmessage.Raw
	}
	return encoded, nil
}
