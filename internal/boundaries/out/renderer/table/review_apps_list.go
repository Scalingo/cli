package table

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/olekukonko/tablewriter"

	"github.com/Scalingo/cli/internal/boundaries/out/renderer"
	"github.com/Scalingo/cli/io"
	"github.com/Scalingo/cli/reviewapps"
	"github.com/Scalingo/cli/utils"
	"github.com/Scalingo/go-utils/errors/v3"
)

type reviewAppsListRenderer struct {
	reviewApps []reviewapps.ListedReviewApp
}

func NewReviewAppsList() renderer.Renderer[[]reviewapps.ListedReviewApp] {
	return &reviewAppsListRenderer{}
}

func (r *reviewAppsListRenderer) Render(ctx context.Context) error {
	if len(r.reviewApps) == 0 {
		io.Status("No review apps found or specified app is not a parent app.")
		return nil
	}

	t := tablewriter.NewWriter(os.Stdout)
	t.Header([]string{"App", "PR", "PR Branch", "Created At", "Status", "URL"})
	for _, listed := range r.reviewApps {
		ra := listed.ReviewApp
		date := ra.CreatedAt.Local().Format(utils.TimeFormat)
		err := t.Append([]string{
			ra.AppName, strconv.Itoa(ra.PullRequest.Number), ra.PullRequest.BranchName,
			date, fmt.Sprintf("%v", ra.LastDeployment.Status), listed.URL,
		})
		if err != nil {
			return errors.Wrap(ctx, err, "append review app to table")
		}
	}

	return t.Render()
}

func (r *reviewAppsListRenderer) SetData(_ context.Context, reviewApps []reviewapps.ListedReviewApp) {
	r.reviewApps = reviewApps
}
