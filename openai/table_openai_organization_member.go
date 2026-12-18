package openai

import (
	"context"
	"net/url"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

const organizationUsersPath = "/organization/users"

type organizationMember struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Email            string `json:"email"`
	Role             string `json:"role"`
	AddedAt          int64  `json:"added_at"`
	APIKeyLastUsedAt int64  `json:"api_key_last_used_at"`
}

func tableOpenAiOrganizationMember() *plugin.Table {
	return &plugin.Table{
		Name:        "openai_organization_member",
		Description: "Members of an OpenAI organization.",
		List: &plugin.ListConfig{
			Hydrate: listOrganizationMembers,
		},
		Get: &plugin.GetConfig{
			KeyColumns: plugin.SingleColumn("id"),
			Hydrate:    getOrganizationMember,
		},
		Columns: []*plugin.Column{
			{Name: "id", Type: proto.ColumnType_STRING, Description: "The ID of the organization member."},
			{Name: "added_at", Type: proto.ColumnType_TIMESTAMP, Transform: transform.FromField("AddedAt").Transform(transform.UnixToTimestamp), Description: "The time when the member was added to the organization."},
			{Name: "api_key_last_used_at", Type: proto.ColumnType_TIMESTAMP, Transform: transform.FromField("APIKeyLastUsedAt").Transform(transform.UnixToTimestamp), Description: "The time of the member's most recent API key use, if reported."},
			{Name: "email", Type: proto.ColumnType_STRING, Description: "The member's email address, if reported."},
			{Name: "name", Type: proto.ColumnType_STRING, Description: "The member's name, if reported."},
			{Name: "role", Type: proto.ColumnType_STRING, Description: "The member's organization role, if reported."},
			{Name: "title", Type: proto.ColumnType_STRING, Transform: transform.FromField("Name").NullIfZero(), Description: "The display name of the member."},
			{Name: "akas", Type: proto.ColumnType_JSON, Transform: transform.From(organizationMemberAKAs), Description: "An array containing the member's API URL."},
			{Name: "tags", Type: proto.ColumnType_JSON, Transform: transform.FromConstant(nil), Description: "A map of tags for the member. OpenAI organization members have no tags."},
		},
	}
}

func listOrganizationMembers(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	client, err := connectAdmin(d)
	if err != nil {
		return nil, err
	}
	params := url.Values{"limit": {"100"}}
	return nil, listAdminPages(ctx, client, organizationUsersPath, params, func(member organizationMember) (bool, error) {
		d.StreamListItem(ctx, member)
		return d.RowsRemaining(ctx) > 0, nil
	})
}

func getOrganizationMember(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	client, err := connectAdmin(d)
	if err != nil {
		return nil, err
	}
	id := d.EqualsQuals["id"].GetStringValue()
	if id == "" {
		return nil, nil
	}
	member := organizationMember{ID: id}
	if err := client.get(ctx, member.path(), nil, &member); err != nil {
		return nil, err
	}
	return member, nil
}

func (member organizationMember) path() string {
	return organizationUsersPath + "/" + url.PathEscape(member.ID)
}

func organizationMemberAKAs(_ context.Context, d *transform.TransformData) (interface{}, error) {
	member := d.HydrateItem.(organizationMember)
	return []string{openAIAPIBaseURL + member.path()}, nil
}
