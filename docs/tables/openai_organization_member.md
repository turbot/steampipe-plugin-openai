---
title: "Steampipe Table: openai_organization_member - Query OpenAI Organization Members using SQL"
description: "List members of an OpenAI organization and review their email addresses, roles, and activity."
---

# Table: openai_organization_member - Query OpenAI Organization Members using SQL

Use this table to review the users listed under [Organization Members](https://platform.openai.com/settings/organization/people/members) in the OpenAI platform. Configure an OpenAI Admin API key through `OPENAI_ADMIN_KEY` or the connection's `admin_api_key` setting. The table lists users in the organization associated with that key. Filter by equality on `id` to retrieve a single member.

## Examples

### List organization members

```sql+postgres
select
  id,
  name,
  email,
  role,
  added_at,
  api_key_last_used_at
from
  openai_organization_member;
```

### Find organization owners

```sql+postgres
select
  name,
  email,
  added_at
from
  openai_organization_member
where
  role = 'owner';
```
