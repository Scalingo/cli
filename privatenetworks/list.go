package privatenetworks

import (
	"context"

	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/cli/internal/boundaries/out/renderer"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
	"github.com/Scalingo/go-utils/pagination"
)

func List(ctx context.Context, domainsRenderer renderer.Renderer[pagination.Paginated[[]scalingo.PrivateNetworkDomain]], app string, paginationReq pagination.Request) error {
	scalingoClient, err := config.ScalingoClient(ctx)
	if err != nil {
		return errors.Wrapf(ctx, err, "get Scalingo client")
	}

	domainNames, err := scalingoClient.PrivateNetworksDomainsList(ctx, app, paginationReq)
	if err != nil {
		return errors.Wrapf(ctx, err, "list private network domains")
	}

	domainsRenderer.SetData(ctx, domainNames)
	err = domainsRenderer.Render(ctx)
	if err != nil {
		return errors.Wrap(ctx, err, "render private network domains")
	}

	return nil
}
