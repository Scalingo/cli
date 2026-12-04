package json

import (
	"context"
	"encoding/json"
	"os"

	"github.com/Scalingo/cli/internal/boundaries/out/renderer"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
	"github.com/Scalingo/go-utils/pagination"
)

type privateNetworkDomainsListRenderer struct {
	domainNames pagination.Paginated[[]scalingo.PrivateNetworkDomain]
}

func NewPrivateNetworkDomainsList() renderer.Renderer[pagination.Paginated[[]scalingo.PrivateNetworkDomain]] {
	return &privateNetworkDomainsListRenderer{}
}

func (r *privateNetworkDomainsListRenderer) Render(ctx context.Context) error {
	err := json.NewEncoder(os.Stdout).Encode(r.domainNames)
	if err != nil {
		return errors.Wrap(ctx, err, "encode private network domains to JSON")
	}
	return nil
}

func (r *privateNetworkDomainsListRenderer) SetData(_ context.Context, domainNames pagination.Paginated[[]scalingo.PrivateNetworkDomain]) {
	r.domainNames = domainNames
}
