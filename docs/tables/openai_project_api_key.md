---
title: "Steampipe Table: openai_project_api_key - Query OpenAI Project API Keys using SQL"
description: "List OpenAI project API keys and monitor their status, ownership, last use, and expiration."
---

# Table: openai_project_api_key - Query OpenAI Project API Keys using SQL

Use this table to inventory user and service account keys in OpenAI projects. Configure an OpenAI Admin API key through `OPENAI_ADMIN_KEY` or the connection's `admin_api_key` setting. The table exposes only redacted key values.

The table scans active and archived projects in the admin key's organization. It includes active and inactive keys whose metadata OpenAI retains, including keys whose owners lost project access. Filter by equality on `project_id` to query a single project. Add equality on `id` to retrieve a single key. Status changes can take time to appear in list results. [OpenAI project API keys](https://developers.openai.com/api/reference/resources/admin/subresources/organization/subresources/projects/subresources/api_keys/methods/list)

## Examples

### Review the key inventory

```sql+postgres
select
  project_id,
  id,
  name,
  status,
  last_used_at,
  expires_at
from
  openai_project_api_key;
```

### Find active keys that were created over 90 days ago and have no recent recorded use

```sql+postgres
select
  id,
  name,
  owner,
  last_used_at
from
  openai_project_api_key
where
  project_id = 'proj_abc'
  and status = 'active'
  and created_at < now() - interval '90 days'
  and (last_used_at is null or last_used_at < now() - interval '90 days');
```
