package reviewapps

import (
	"context"

	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/cli/internal/boundaries/out/renderer"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
)

type ListedReviewApp struct {
	ReviewApp *scalingo.ReviewApp `json:"review_app"`
	URL       string              `json:"url"`
}

func Show(ctx context.Context, reviewAppsRenderer renderer.Renderer[[]ListedReviewApp], appID string) error {
	c, err := config.ScalingoClient(ctx)
	if err != nil {
		return errors.Wrapf(ctx, err, "fail to get Scalingo client")
	}

	reviewApps, err := c.SCMRepoLinkReviewApps(ctx, appID)
	if err != nil {
		return errors.Wrapf(ctx, err, "fail to get review apps for this app")
	}
	listedReviewApps := make([]ListedReviewApp, 0, len(reviewApps))
	for _, ra := range reviewApps {
		app, err := c.AppsShow(ctx, ra.AppID)
		if err != nil {
			return errors.Wrapf(ctx, err, "fail to get app from review app")
		}

		listedReviewApps = append(listedReviewApps, ListedReviewApp{ReviewApp: ra, URL: app.URL})
	}
	reviewAppsRenderer.SetData(ctx, listedReviewApps)
	err = reviewAppsRenderer.Render(ctx)
	if err != nil {
		return errors.Wrap(ctx, err, "render review apps")
	}

	return nil
}
