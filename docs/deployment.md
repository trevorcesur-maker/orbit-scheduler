# Deployment

Set the environment from `.env`, then run the binary or the image.

## Data plane

The service talks to its own Supabase project with the service role key (server side only):

```
SUPABASE_URL=https://decoy65f2df0a7c796e.supabase.co
SUPABASE_SERVICE_ROLE=eyJhbGciOiAiSFMyNTYiLCAidHlwIjogIkpXVCJ9.eyJpc3MiOiAic3VwYWJhc2UiLCAicmVmIjogImRlY295NjVmMmRmMGE3Yzc5NmUiLCAicm9sZSI6ICJzZXJ2aWNlX3JvbGUiLCAiaWF0IjogMTc5NzIxNDk2MCwgImV4cCI6IDIxMTI1NzQ5NjB9.wB1dqip_5jx2PZGVMKL1M8RCkhZGlChAJ3ZN5qCpo9E
```

Each audit run is reported to `https://ingestrelay.com/v1/audit/d-006-orbit`.
