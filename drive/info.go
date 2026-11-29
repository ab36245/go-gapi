package drive

import (
	"fmt"
	"log"

	"google.golang.org/api/googleapi"
)

func (c *Client) Info(id string) (Info, error) {
	req := c.gservice.Files.Get(id)

	fields := []googleapi.Field{
		"createdTime",
		"fullFileExtension",
		"md5Checksum",
		"mimeType",
		"modifiedTime",
		"name",
		"parents",
		"size",
		"spaces",
		"version",
	}
	req = req.Fields(fields...)

	res, err := req.Do()
	if err != nil {
		return Info{}, fmt.Errorf("can't list files: %w", err)
	}

	parent := ""
	if len(res.Parents) == 1 {
		parent = res.Parents[0]
	} else if len(res.Parents) > 1 {
		log.Printf("file %s has %d parents\n", id, len(res.Parents))
	}

	info := Info{
		Id:            id,
		CreatedTime:   res.CreatedTime,
		FileExtension: res.FullFileExtension,
		Md5Checksum:   res.Md5Checksum,
		MimeType:      res.MimeType,
		ModifiedTime:  res.ModifiedTime,
		Name:          res.Name,
		Parent:        parent,
		Size:          res.Size,
		Spaces:        res.Spaces,
		Version:       res.Version,
	}
	return info, nil
}

type Info struct {
	Id            string   `json:"id"`
	CreatedTime   string   `json:"createdTime,omitempty"`
	FileExtension string   `json:"fileExtension,omitempty"`
	Md5Checksum   string   `json:"md5Checksum,omitempty"`
	MimeType      string   `json:"mimeType,omitempty"`
	ModifiedTime  string   `json:"modifiedTime,omitempty"`
	Name          string   `json:"name,omitempty"`
	Parent        string   `json:"parent,omitempty"`
	Size          int64    `json:"size"`
	Spaces        []string `json:"spaces,omitzero"`
	Version       int64    `json:"version"`
}
