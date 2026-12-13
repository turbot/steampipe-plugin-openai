package openai

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/turbot/steampipe-plugin-sdk/v5/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin/transform"
)

type projectAPIKey struct {
	ProjectID          string          `json:"-"`
	ID                 string          `json:"id"`
	Name               string          `json:"name"`
	RedactedValue      string          `json:"redacted_value"`
	Status             string          `json:"status"`
	OwnerProjectAccess string          `json:"owner_project_access"`
	CreatedAt          int64           `json:"created_at"`
	LastUsedAt         int64           `json:"last_used_at"`
	ExpiresAt          int64           `json:"expires_at"`
	DeletedAt          int64           `json:"deleted_at"`
	Owner              json.RawMessage `json:"owner"`
}

func tableOpenAiProjectAPIKey() *plugin.Table {
	return &plugin.Table{
		Name:        "openai_project_api_key",
		Description: "API key metadata for OpenAI projects.",
		List: &plugin.ListConfig{
			KeyColumns: plugin.OptionalColumns([]string{"project_id"}),
			Hydrate:    listProjectAPIKeys,
		},
		Get: &plugin.GetConfig{
			KeyColumns: plugin.AllColumns([]string{"project_id", "id"}),
			Hydrate:    getProjectAPIKey,
		},
		Columns: []*plugin.Column{
			{Name: "id", Type: proto.ColumnType_STRING, Description: "The ID of the API key."},
			{Name: "project_id", Type: proto.ColumnType_STRING, Transform: transform.FromField("ProjectID"), Description: "The ID of the project that contains the API key."},
			{Name: "created_at", Type: proto.ColumnType_TIMESTAMP, Transform: transform.FromField("CreatedAt").Transform(transform.UnixToTimestamp), Description: "The time when the API key was created."},
			{Name: "deleted_at", Type: proto.ColumnType_TIMESTAMP, Transform: transform.FromField("DeletedAt").Transform(transform.UnixToTimestamp), Description: "The time when the API key was deleted, if reported."},
			{Name: "expires_at", Type: proto.ColumnType_TIMESTAMP, Transform: transform.FromField("ExpiresAt").Transform(transform.UnixToTimestamp), Description: "The time when the API key expires, if configured."},
			{Name: "last_used_at", Type: proto.ColumnType_TIMESTAMP, Transform: transform.FromField("LastUsedAt").Transform(transform.UnixToTimestamp), Description: "The time when the API key was last used, if reported."},
			{Name: "name", Type: proto.ColumnType_STRING, Description: "The name of the API key."},
			{Name: "owner", Type: proto.ColumnType_JSON, Description: "Details of the user or service account that owns the API key."},
			{Name: "owner_project_access", Type: proto.ColumnType_STRING, Description: "The project access status of the key owner."},
			{Name: "redacted_value", Type: proto.ColumnType_STRING, Description: "The redacted value of the API key."},
			{Name: "status", Type: proto.ColumnType_STRING, Description: "The status of the API key, either active or inactive."},
			{Name: "title", Type: proto.ColumnType_STRING, Transform: transform.FromField("Name").NullIfZero(), Description: "The display name of the API key."},
			{Name: "akas", Type: proto.ColumnType_JSON, Transform: transform.From(projectAPIKeyAKAs), Description: "An array containing the API URL that uniquely identifies the API key."},
			{Name: "tags", Type: proto.ColumnType_JSON, Transform: transform.FromConstant(nil), Description: "A map of tags for the API key. OpenAI project API keys have no tags."},
		},
	}
}

func listProjectAPIKeys(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	client, err := connectAdmin(d)
	if err != nil {
		return nil, err
	}
	return nil, client.listProjectAPIKeys(ctx, d.EqualsQuals["project_id"].GetStringValue(), func(key projectAPIKey) bool {
		d.StreamListItem(ctx, key)
		return d.RowsRemaining(ctx) > 0
	})
}

func (c *adminClient) listProjectAPIKeys(ctx context.Context, projectID string, stream func(projectAPIKey) bool) error {
	more := true
	listKeys := func(projectID string) error {
		params := url.Values{"status": {"all"}, "owner_project_access": {"any"}}
		return listAdminPages(ctx, c, projectAPIKeysPath(projectID), params, func(key projectAPIKey) (bool, error) {
			key.ProjectID = projectID
			more = stream(key)
			return more, nil
		})
	}
	if projectID != "" {
		return listKeys(projectID)
	}

	type project struct {
		ID string `json:"id"`
	}
	params := url.Values{"include_archived": {"true"}, "limit": {"100"}}
	return listAdminPages(ctx, c, "/organization/projects", params, func(project project) (bool, error) {
		err := listKeys(project.ID)
		return more, err
	})
}

func getProjectAPIKey(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	client, err := connectAdmin(d)
	if err != nil {
		return nil, err
	}
	projectID := d.EqualsQuals["project_id"].GetStringValue()
	keyID := d.EqualsQuals["id"].GetStringValue()
	if projectID == "" || keyID == "" {
		return nil, nil
	}

	key := projectAPIKey{ProjectID: projectID, ID: keyID}
	params := url.Values{"include_disabled": {"true"}}
	err = client.get(ctx, key.path(), params, &key)
	if err != nil {
		return nil, err
	}
	return key, nil
}

func projectAPIKeysPath(projectID string) string {
	return "/organization/projects/" + url.PathEscape(projectID) + "/api_keys"
}

func (key projectAPIKey) path() string {
	return projectAPIKeysPath(key.ProjectID) + "/" + url.PathEscape(key.ID)
}

func projectAPIKeyAKAs(_ context.Context, d *transform.TransformData) (interface{}, error) {
	key := d.HydrateItem.(projectAPIKey)
	return []string{openAIAPIBaseURL + key.path()}, nil
}
