package drive

import (
	"fmt"
	"iter"
)

func (c *Client) List(options ListOptions) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		q := options.Q()
		pageToken := ""
		for {
			req := c.gservice.Files.List()
			if q != "" {
				req = req.Q(q)
			}
			if pageToken != "" {
				req = req.PageToken(pageToken)
			}
			if options.PageSize > 0 {
				req = req.PageSize(options.PageSize)
			}
			req = req.Fields("nextPageToken, files(id)")
			res, err := req.Do()
			if err != nil {
				yield("", fmt.Errorf("can't list files: %w", err))
				return
			}
			if len(res.Files) == 0 {
				return
			}
			for _, file := range res.Files {
				if !yield(file.Id, nil) {
					return
				}
			}
			if res.NextPageToken == "" {
				return
			}
			pageToken = res.NextPageToken
		}
	}
}

type ListOptions struct {
	PageSize int64
}

func (o ListOptions) Q() string {
	return ""
}
