# URL Shortener API (v1)

This document defines the API contract used by the frontend dashboard in `frontend/`.

Current status: `backend/cmd/mockapi/main.go` serves this contract using in-memory mock data.

Run backend mock API:

```bash
cd backend
make mock
```

## Base URL

- Local default: `http://localhost:8080`
- Prefix: `/api/v1`

## Data Model

```json
{
  "id": "6f5e4d1c-7cb7-4ea0-8fd0-4f07ffef1769",
  "longUrl": "https://example.com/articles/how-to-build-url-shortener",
  "shortCode": "aB12xY",
  "shortUrl": "http://localhost:8080/aB12xY",
  "clickCount": 0,
  "createdAt": "2026-06-28T10:00:00Z"
}
```

## Endpoints

### 1. Create short URL

- Method: `POST`
- Path: `/api/v1/urls`
- Content-Type: `application/json`

Request body:

```json
{
  "longUrl": "https://example.com/some/very/long/path"
}
```

Success response (`201 Created`):

```json
{
  "data": {
    "id": "6f5e4d1c-7cb7-4ea0-8fd0-4f07ffef1769",
    "longUrl": "https://example.com/some/very/long/path",
    "shortCode": "aB12xY",
    "shortUrl": "http://localhost:8080/aB12xY",
    "clickCount": 0,
    "createdAt": "2026-06-28T10:00:00Z"
  }
}
```

Validation error (`400 Bad Request`):

```json
{
  "error": "invalid longUrl"
}
```

### 2. List all URL records

- Method: `GET`
- Path: `/api/v1/urls`

Success response (`200 OK`):

```json
{
  "data": [
    {
      "id": "6f5e4d1c-7cb7-4ea0-8fd0-4f07ffef1769",
      "longUrl": "https://example.com/some/very/long/path",
      "shortCode": "aB12xY",
      "shortUrl": "http://localhost:8080/aB12xY",
      "clickCount": 8,
      "createdAt": "2026-06-28T10:00:00Z"
    }
  ]
}
```

### 3. Redirect by short code

- Method: `GET`
- Path: `/{shortCode}`

Success response:

- Status: `302 Found` (or `307 Temporary Redirect`)
- Header: `Location: <longUrl>`

Not found response (`404 Not Found`):

```json
{
  "error": "short code not found"
}
```

## Notes for Frontend Integration

- The frontend expects `data` in response JSON for both create and list APIs.
- For local frontend use, backend should allow CORS from your frontend origin (for example `http://localhost:5173` or similar).
- Mock API data is stored in memory and resets when the backend process restarts.
