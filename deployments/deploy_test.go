package deployments

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Scalingo/go-scalingo/v11"
)

func TestDeployArchiveSource(t *testing.T) {
	const sourceID = "2a74bbe3-5da8-473c-b2f6-293d3b52d64d"
	const remoteArchiveURL = "https://example.com/archive.tgz"
	release := "release"
	whitespace := " "
	empty := ""

	tests := []struct {
		name       string
		path       string
		gitRef     *string
		upload     bool
		war        bool
		wantParams string
	}{
		{
			name:       "deploy a local archive by source ID",
			path:       "archive.tgz",
			gitRef:     &release,
			upload:     true,
			wantParams: `{"deployment":{"git_ref":"release","source_id":"` + sourceID + `"}}`,
		},
		{
			name:       "deploy a WAR by source ID",
			path:       "app.war",
			gitRef:     &release,
			upload:     true,
			war:        true,
			wantParams: `{"deployment":{"git_ref":"release","source_id":"` + sourceID + `"}}`,
		},
		{
			name:       "deploy a remote archive without a Git reference",
			path:       remoteArchiveURL,
			wantParams: `{"deployment":{"git_ref":null,"source_url":"` + remoteArchiveURL + `"}}`,
		},
		{
			name:       "forward a whitespace-only Git reference unchanged",
			path:       remoteArchiveURL,
			gitRef:     &whitespace,
			wantParams: `{"deployment":{"git_ref":" ","source_url":"` + remoteArchiveURL + `"}}`,
		},
		{
			name:       "forward an explicitly empty Git reference unchanged",
			path:       remoteArchiveURL,
			gitRef:     &empty,
			wantParams: `{"deployment":{"git_ref":"","source_url":"` + remoteArchiveURL + `"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.path
			if tt.upload {
				path = filepath.Join(t.TempDir(), path)
				require.NoError(t, os.WriteFile(path, []byte("archive contents"), 0o600))
			}

			var uploaded atomic.Bool
			var deployed atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/v1/sources":
					assert.True(t, tt.upload)
					assert.Equal(t, http.MethodPost, r.Method)
					w.WriteHeader(http.StatusCreated)
					_, err := io.WriteString(w, `{"source":{"id":"`+sourceID+`","upload_url":"http://`+r.Host+`/upload"}}`)
					assert.NoError(t, err)
				case "/upload":
					assert.True(t, tt.upload)
					assert.Equal(t, http.MethodPut, r.Method)
					size, err := io.Copy(io.Discard, r.Body)
					assert.NoError(t, err)
					assert.Positive(t, size)
					uploaded.Store(true)
					w.WriteHeader(http.StatusOK)
				case "/v1/apps/my-app/deployments":
					assert.Equal(t, tt.upload, uploaded.Load())
					assert.Equal(t, http.MethodPost, r.Method)
					body, err := io.ReadAll(r.Body)
					if !assert.NoError(t, err) {
						return
					}
					assert.JSONEq(t, tt.wantParams, string(body))
					deployed.Store(true)
					w.WriteHeader(http.StatusCreated)
					_, err = io.WriteString(w, `{"deployment":{"id":"deployment-id"}}`)
					assert.NoError(t, err)
				default:
					t.Errorf("unexpected request to %s", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()

			ctx := t.Context()
			client, err := scalingo.New(ctx, scalingo.ClientConfig{
				APIEndpoint:          server.URL,
				StaticTokenGenerator: scalingo.NewStaticTokenGenerator("test"),
			})
			require.NoError(t, err)

			deploy := deployArchive
			if tt.war {
				deploy = deployWar
			}
			require.NoError(t, deploy(ctx, client, "my-app", path, tt.gitRef, DeployOpts{NoFollow: true}))
			assert.True(t, deployed.Load())
		})
	}
}
