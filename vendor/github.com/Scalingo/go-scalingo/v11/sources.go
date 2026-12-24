package scalingo

import (
	"context"
	"time"

	"github.com/Scalingo/go-utils/errors/v3"
)

type SourcesService interface {
	SourcesCreate(context.Context) (*Source, error)
}

var _ SourcesService = (*Client)(nil)

type SourcesCreateResponse struct {
	Source *Source `json:"source"`
}

type Source struct {
	ID        string `json:"id"`
	UploadURL string `json:"upload_url"`
	// ExpiredAt is the deadline to upload the archive and request a deployment.
	ExpiredAt *time.Time `json:"expired_at"`
}

// SourcesCreate allocates an upload. The API returns 429 when the caller reaches
// their source creation limit, or 503 when source creation is disabled.
func (c *Client) SourcesCreate(ctx context.Context) (*Source, error) {
	var sourceRes SourcesCreateResponse
	err := c.ScalingoAPI().ResourceAdd(ctx, "sources", nil, &sourceRes)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "create source")
	}

	return sourceRes.Source, nil
}
