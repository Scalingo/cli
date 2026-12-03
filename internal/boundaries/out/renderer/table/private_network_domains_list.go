package table

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/olekukonko/tablewriter"

	"github.com/Scalingo/cli/internal/boundaries/out/renderer"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
	"github.com/Scalingo/go-utils/pagination"
)

const containerTypeWeb = "web"

type privateNetworkDomainsListRenderer struct {
	domainNames pagination.Paginated[[]scalingo.PrivateNetworkDomain]
}

func NewPrivateNetworkDomainsList() renderer.Renderer[pagination.Paginated[[]scalingo.PrivateNetworkDomain]] {
	return &privateNetworkDomainsListRenderer{}
}

func (r *privateNetworkDomainsListRenderer) Render(ctx context.Context) error {
	t := tablewriter.NewWriter(os.Stdout)
	t.Header([]string{"Container Type", "Domain Name"})

	// The container type is the 6th part of the domain name when split by "." and reversed.
	const containerTypeIndex = 5
	for _, domain := range r.domainNames.Data {
		containerType := containerTypeWeb
		parts := strings.Split(domain, ".")
		slices.Reverse(parts)
		if len(parts) > containerTypeIndex {
			containerType = parts[containerTypeIndex]
		}
		err := t.Append([]string{containerType, domain})
		if err != nil {
			return errors.Wrap(ctx, err, "append row to table")
		}
	}

	err := t.Render()
	if err != nil {
		return errors.Wrap(ctx, err, "render table")
	}

	fmt.Printf("Page %d/%d\nTotal number of domains %d\n", r.domainNames.Meta.CurrentPage, r.domainNames.Meta.TotalPages, r.domainNames.Meta.TotalCount)
	return nil
}

func (r *privateNetworkDomainsListRenderer) SetData(_ context.Context, domainNames pagination.Paginated[[]scalingo.PrivateNetworkDomain]) {
	r.domainNames = domainNames
}
