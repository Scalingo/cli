package update

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/Scalingo/cli/io"
	"github.com/Scalingo/cli/services/github"
	"github.com/Scalingo/go-utils/errors/v3"
	githubapi "github.com/google/go-github/v88/github"
)

func ShowLastChangelog(ctx context.Context) error {
	githubClient, err := github.NewClient(ctx)
	if err != nil {
		return errors.Wrapf(ctx, err, "initialize GitHub client")
	}

	cliLastRelease, err := githubClient.GetLatestRelease(ctx)
	if err != nil {
		return errors.Wrapf(ctx, err, "get last CLI release")
	}

	if cliLastRelease.GetBody() == "" {
		io.Warning("GitHub last release is empty")
		return nil
	}

	fmt.Printf("Changelog of the version %v\n\n", cliLastRelease.GetTagName())
	fmt.Printf("%v\n\n", strings.ReplaceAll(cliLastRelease.GetBody(), "\\r\\n", "\r\n"))

	return nil
}

type releaseLister interface {
	ListReleases(context.Context, int) ([]*githubapi.RepositoryRelease, int, error)
}

// releasesBetween returns published releases from to down to, but excluding, from.
func releasesBetween(ctx context.Context, client releaseLister, from, to string) ([]*githubapi.RepositoryRelease, string, string, error) {
	normalize := func(s string) string { return strings.TrimPrefix(s, "v") }
	var releases []*githubapi.RepositoryRelease
	foundTo := false
	var toTag string
	for page := 1; page != 0; {
		batch, next, err := client.ListReleases(ctx, page)
		if err != nil {
			return nil, "", "", err
		}
		for _, release := range batch {
			if release.GetDraft() || release.GetPrerelease() {
				continue
			}
			tag := normalize(release.GetTagName())
			if !foundTo && tag == normalize(to) {
				foundTo = true
				toTag = release.GetTagName()
			}
			if tag == normalize(from) {
				if !foundTo {
					return nil, "", "", fmt.Errorf("release %q not found before %q", to, from)
				}
				return releases, release.GetTagName(), toTag, nil
			}
			if foundTo {
				releases = append(releases, release)
			}
		}
		if next != 0 && next <= page {
			return nil, "", "", fmt.Errorf("invalid release pagination: %d", next)
		}
		page = next
	}
	return nil, "", "", fmt.Errorf("release range %q to %q not found", from, to)
}

func ShowChangelogSince(ctx context.Context, from, to string) error {
	client, err := github.NewClient(ctx)
	if err != nil {
		return err
	}
	releases, fromTag, toTag, err := releasesBetween(ctx, client, from, to)
	if err != nil {
		return err
	}
	for _, release := range releases {
		fmt.Printf("Changelog of the version %s\n\n%s\n\n", release.GetTagName(), strings.ReplaceAll(release.GetBody(), "\\r\\n", "\r\n"))
	}
	fmt.Printf("Full Changelog: https://github.com/Scalingo/cli/compare/%s...%s\n", url.PathEscape(fromTag), url.PathEscape(toTag))
	return nil
}
