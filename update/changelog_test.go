package update

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	githubapi "github.com/google/go-github/v88/github"
)

type testReleasePages map[int][]*githubapi.RepositoryRelease

func (p testReleasePages) ListReleases(_ context.Context, page int) ([]*githubapi.RepositoryRelease, int, error) {
	if page == 0 {
		return nil, 0, fmt.Errorf("invalid page")
	}
	if _, ok := p[page]; !ok {
		return nil, 0, fmt.Errorf("missing page %d", page)
	}
	next := 0
	if _, ok := p[page+1]; ok {
		next = page + 1
	}
	return p[page], next, nil
}

func testRelease(tag string) *githubapi.RepositoryRelease {
	return &githubapi.RepositoryRelease{TagName: &tag}
}

func TestReleasesBetween(t *testing.T) {
	pre := testRelease("2.1.0-rc1")
	prerelease := true
	pre.Prerelease = &prerelease
	pages := testReleasePages{
		1: {testRelease("3.0.0"), testRelease("2.0.0"), pre},
		2: {testRelease("1.5.0"), testRelease("1.0.0")},
	}
	for _, tc := range []struct {
		name, from, to string
		want           []string
		wantErr        bool
	}{
		{name: "multiple pages", from: "v1.0.0", to: "2.0.0", want: []string{"2.0.0", "1.5.0"}},
		{name: "same version", from: "2.0.0", to: "2.0.0"},
		{name: "missing old version", from: "0.9.0", to: "2.0.0", wantErr: true},
		{name: "missing new version", from: "1.0.0", to: "4.0.0", wantErr: true},
		{name: "reverse range", from: "3.0.0", to: "1.0.0", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, fromTag, toTag, err := releasesBetween(context.Background(), pages, tc.from, tc.to)
			if (err != nil) != tc.wantErr {
				t.Fatalf("releasesBetween() error = %v, want error %v", err, tc.wantErr)
			}
			var tags []string
			for _, release := range got {
				tags = append(tags, release.GetTagName())
			}
			if !reflect.DeepEqual(tags, tc.want) {
				t.Fatalf("releasesBetween() = %v, want %v", tags, tc.want)
			}
			if tc.name == "multiple pages" && (fromTag != "1.0.0" || toTag != "2.0.0") {
				t.Fatalf("resolved tags = %q...%q, want %q...%q", fromTag, toTag, "1.0.0", "2.0.0")
			}
		})
	}
}
