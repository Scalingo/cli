package json

import (
	"context"
	"encoding/json"
	"os"

	"github.com/Scalingo/cli/internal/boundaries/out/renderer"
	"github.com/Scalingo/cli/reviewapps"
	"github.com/Scalingo/go-utils/errors/v3"
)

type reviewAppsListRenderer struct {
	reviewApps []reviewapps.ListedReviewApp
}

type reviewAppsListResponse struct {
	ReviewApps []reviewapps.ListedReviewApp `json:"review_apps"`
}

func NewReviewAppsList() renderer.Renderer[[]reviewapps.ListedReviewApp] {
	return &reviewAppsListRenderer{}
}

func (r *reviewAppsListRenderer) Render(ctx context.Context) error {
	err := json.NewEncoder(os.Stdout).Encode(reviewAppsListResponse{ReviewApps: r.reviewApps})
	if err != nil {
		return errors.Wrap(ctx, err, "encode review apps list to JSON")
	}
	return nil
}

func (r *reviewAppsListRenderer) SetData(_ context.Context, reviewApps []reviewapps.ListedReviewApp) {
	r.reviewApps = reviewApps
}
