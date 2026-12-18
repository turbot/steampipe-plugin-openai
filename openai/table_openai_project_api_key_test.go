package openai

import (
	"context"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

type adminTestTransport func(*http.Request) (*http.Response, error)

func (transport adminTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func TestListProjectAPIKeys(t *testing.T) {
	const projects = "/organization/projects"
	const firstKeys = projects + "/proj_first/api_keys"
	const archivedKeys = projects + "/proj_archived/api_keys"
	const keyFilters = "owner_project_access=any&status=all"

	responses := map[string]string{
		projects + "?include_archived=true&limit=100":                  `{"data":[{"id":"proj_first"}],"has_more":true,"last_id":"proj_first"}`,
		projects + "?after=proj_first&include_archived=true&limit=100": `{"data":[{"id":"proj_archived"}]}`,
		firstKeys + "?" + keyFilters:                                   `{"data":[{"id":"key_active","status":"active","last_used_at":1700000000}],"has_more":true,"last_id":"key_active"}`,
		firstKeys + "?after=key_active&" + keyFilters:                  `{"data":[{"id":"key_inactive","status":"inactive","last_used_at":null,"value":"must_not_be_exposed"}]}`,
		archivedKeys + "?" + keyFilters:                                `{"data":[{"id":"key_archived","status":"inactive"}]}`,
	}

	tests := []struct {
		name        string
		projectID   string
		stopAtFirst bool
		requests    []string
		keys        []projectAPIKey
	}{
		{
			name: "organization inventory",
			requests: []string{
				projects + "?include_archived=true&limit=100",
				firstKeys + "?" + keyFilters,
				firstKeys + "?after=key_active&" + keyFilters,
				projects + "?after=proj_first&include_archived=true&limit=100",
				archivedKeys + "?" + keyFilters,
			},
			keys: []projectAPIKey{
				{ProjectID: "proj_first", ID: "key_active", Status: "active", LastUsedAt: 1700000000},
				{ProjectID: "proj_first", ID: "key_inactive", Status: "inactive"},
				{ProjectID: "proj_archived", ID: "key_archived", Status: "inactive"},
			},
		},
		{
			name:      "project filter",
			projectID: "proj_archived",
			requests:  []string{archivedKeys + "?" + keyFilters},
			keys:      []projectAPIKey{{ProjectID: "proj_archived", ID: "key_archived", Status: "inactive"}},
		},
		{
			name:        "stop streaming early",
			stopAtFirst: true,
			requests:    []string{projects + "?include_archived=true&limit=100", firstKeys + "?" + keyFilters},
			keys:        []projectAPIKey{{ProjectID: "proj_first", ID: "key_active", Status: "active", LastUsedAt: 1700000000}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests []string
			client := &adminClient{
				apiKey:  "test-admin-key",
				baseURL: "https://example.test",
				httpClient: &http.Client{Transport: adminTestTransport(func(req *http.Request) (*http.Response, error) {
					path := req.URL.RequestURI()
					requests = append(requests, path)
					if req.Method != http.MethodGet || req.Header.Get("Authorization") != "Bearer test-admin-key" {
						t.Fatalf("unexpected method or authorization for %s", path)
					}
					body, ok := responses[path]
					if !ok {
						t.Fatalf("unexpected request %s", path)
					}
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
				})},
			}
			var keys []projectAPIKey
			err := client.listProjectAPIKeys(context.Background(), tt.projectID, func(key projectAPIKey) bool {
				keys = append(keys, key)
				return !tt.stopAtFirst
			})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(requests, tt.requests) {
				t.Errorf("requests = %v, want %v", requests, tt.requests)
			}
			if !reflect.DeepEqual(keys, tt.keys) {
				t.Errorf("keys = %+v, want %+v", keys, tt.keys)
			}
		})
	}
}
