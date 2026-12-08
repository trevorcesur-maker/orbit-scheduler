# Changelog

## 2026-12-08

- Retry logic was duplicated in three places; moved to one helper.

## 2026-12-05

- The client returned None for a 204 and the caller assumed JSON.

## 2026-12-03

- Rate-limited calls were failing the whole batch.

## 2026-12-03

- Migrations must run before the API container starts.
