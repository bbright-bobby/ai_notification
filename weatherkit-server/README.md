# Notification + Weather Server — README

This repository contains a Go server that generates slot-based push-notification content for a food/restaurant platform. It integrates:

- a local weather API
- a geocoding service (MapTiler-style)
- a product catalog API
- an AI agent endpoint (DigitalOcean agent) to generate notification text

Current repository layout (relevant files):

- `main.go` — HTTP server exposing `/generate` (primary entrypoint).
- `data.go` — helper functions used by the server (product fetching, geocoding parsing, weather fetching, AI prompt generation, festival lookup).
- `server/` — contains `AuthKey_*.p8` and `main1.go` (alternate example).
- `go.mod`, `go.sum` — module files.

## Preconditions / prerequisites

- Go 1.20+ installed and on PATH. Verify with:

```powershell
go version
```

- Network access to external endpoints used by the server:
  - Product API: `https://1rpapp.in/v1/fetch-all-products?tenant_id=...`
  - MapTiler geocoding API: `https://api.maptiler.com/geocoding`
  - AI agent endpoint (DigitalOcean) — optional
  - Local weather API (default `http://localhost:8080/weather`) — you can run a mock or point to a remote weather endpoint

## Quick start (run server)

Open PowerShell in this folder and run:

```powershell
# Run directly (development)
go run main.go data.go

# Or build a binary and run it
go build -o notif.exe main.go data.go
.\notif.exe
```

Server port defaults to `8081`. To change the port:

```powershell
$env:PORT = "8082"
go run main.go data.go
```

## Environment variables and configuration

Recommended environment variables (PowerShell examples):

```powershell
# MapTiler geocoding key (preferred over hard-coded value in source)
$env:MAPTILER_KEY = "your_maptiler_key"

# Local weather API URL (if different)
$env:LOCAL_WEATHER_API_URL = "http://localhost:8080/weather"

# Server port
$env:PORT = "8081"

# Optional DB connection for festival lookup
$env:DB_HOST = "15.206.128.228"
$env:DB_PORT = "5432"
$env:DB_USER = "postgres"
$env:DB_PASSWORD = "psql"
$env:DB_NAME = "postgres"

# Optional AI agent config (DigitalOcean agent used in code)
$env:DIGITALOCEAN_AGENT_ENDPOINT = "https://..."
$env:DIGITALOCEAN_ACCESS_KEY = "..."
```

Note: `data.go` includes defaults; prefer setting actual keys through env vars and updating the code to use `getEnv` where appropriate.

## /generate API

POST http://localhost:8081/generate

Request JSON (`RequestData`):

```json
{
  "latitude": 17.6868,
  "longitude": 83.2185,
  "tenant_id": "tenant123",
  "frequency": 6,
  "selected_slots": ["evening", "night"]
}
```

Example using PowerShell `Invoke-RestMethod`:

```powershell
$payload = @{
  latitude = 17.6868
  longitude = 83.2185
  tenant_id = 'tenant123'
  frequency = 6
  selected_slots = @('evening','night')
} | ConvertTo-Json -Depth 6

Invoke-RestMethod -Uri http://localhost:8081/generate -Method Post -Body $payload -ContentType 'application/json'
```

## Example response (truncated)

```json
{
  "working_hours": "6 notifications across 2 slots",
  "frequency": 6,
  "slots": [ ... ],
  "weather": { "currentWeather": { "temperature": 28.98, "conditionCode": "PartlyCloudy" }},
  "location": "Visakhapatnam (Urban), Andhra Pradesh, India",
  "district": "Visakhapatnam (Urban)",
  "state": "Andhra Pradesh",
  "country": "India",
  "timestamp": "2025-10-16T09:03:17+05:30"
}
```

## Troubleshooting

### Geocoding returns 403 (Forbidden)

If MapTiler geocoding returns `403`, consider these steps:

1. Ensure `MapTilerKey` is valid and set. Update `data.go` to read from `MAPTILER_KEY` environment variable using `getEnv`.
2. Ensure requests include a `User-Agent` header. `data.go` sets `Accept-Encoding`; add `User-Agent` if necessary:

```go
req.Header.Set("User-Agent", "NotificationService/1.0 (your-email@example.com)")
```

3. Check provider rate limits/IP blocks.

### Local weather API unreachable

Set `LOCAL_WEATHER_API_URL` to a reachable weather service or run a mock service on port 8080.

### Festival DB lookup fails

The festival lookup uses PostgreSQL. If you don't provide DB credentials it simply returns an empty list; to enable it, set the `DB_*` env vars.

### Build / run issues

- If you get `main redeclared`, build/run only the relevant files, e.g. `go run main.go data.go`.

## Development suggestions

- Replace hard-coded keys with environment vars and update the code to call `getEnv` (helper in `data.go`).
- Add `dev-setup.ps1` to export env vars for development.
- Add unit tests for `parseTiming` and `fetchProductsForSlot`.

---

If you'd like, I can:

- Update `data.go` to prefer `MAPTILER_KEY` from environment variables and remove the hard-coded key.
- Add `dev-setup.ps1` and `.env.example` demonstrating required variables.
- Add a small mock server for product responses to enable testing without remote dependencies.

Tell me which of the above you'd like me to implement next and I'll proceed.

---

## Table of contents

- Getting started
  - Prerequisites
  - Clone repository
  - Configure environment
- Project layout
- Key files and their purpose
- How to run
  - Run product recommendation / notification generator
  - Run the geocoding helper (`loc.go`)
  - Run other utilities (test harness)
- Example outputs
- Troubleshooting
  - Geocoding 403 Forbidden
  - Build errors
- Development notes
- License & credits

---

## Getting started

### Prerequisites

- Go 1.20+ installed and available in your PATH. Verify with:

```powershell
go version
```

- Internet access to call the external APIs (the project calls https://mobilemaps.1rpapp.in and https://1rpapp.in/v1 by default).

- Optional: API credentials for the geocoding service or product API if your deployment requires them.

### Clone repository

If you don't already have the repo locally, clone it:

```powershell
git clone <your-repo-url> notif-ai
cd notif-ai\weatherkit-server
```

### Configure environment

There are no required environment variables in this repo by default, but some endpoints may require API keys in your environment. If you need to provide API keys, set them in PowerShell like:

```powershell
$env:GEOCODING_API_KEY = "your_key_here"
$env:PRODUCT_API_KEY = "your_product_key"
```

Note: The code currently adds a `User-Agent` header to the geocoding request to avoid being blocked. If your geocoding provider requires an API key, you must add it to the code (see Troubleshooting section).

---

## Project layout

```
weatherkit-server/              
  ├─ server/                              
  ├─ main.go                 
  ├─ data.go                            
  ├─ README.md
  
```

---

## Key files and purpose

- `main.go` — Primary example runner that demonstrates generating notifications using weather and product suggestions (imports `utils`).
-
---

## How to run

All commands below assume you are in the `weatherkit-server` folder and using PowerShell.

### 1) Quick run: geocoding helper (`loc.go`)

This interactive CLI will prompt you for latitude and longitude and print district/state/country.

```powershell
go run loc.go
```

Enter latitude and longitude when prompted (example):

```
Enter latitude: 15.5057
Enter longitude: 80.0499
```

Expected output (when successful):

```
✓ Location Information:
  District: Visakhapatnam (Urban)
  State: Andhra Pradesh
  Country: India
```

If you receive a 403 Forbidden, see Troubleshooting below.

### 2) Run the main notification generator (`main.go`)

The `main.go` file is an example runner showing how to build slot-based notifications. Run it with:

```powershell
go run main.go
```

Depending on the command-line prompts, it will call `utils` functions and may require a valid tenant ID or API endpoints to be available.

### 3) Run test harness (`test.go`)

`test.go` contains sample flows and can be used for experimentation. Run it with:

```powershell
go run test.go
```

---

## Example usage and expected JSON output

A typical output from the notification generator is a JSON payload containing slots, suggested products, weather, location, and timestamps. Example snippet (truncated):

```json
{
  "working_hours": "6 notifications across 2 slots",
  "frequency": 6,
  "slots": [ ... ],
  "weather": { "currentWeather": { "temperature": 28.98, "conditionCode": "PartlyCloudy" }},
  "location": "Visakhapatnam (Urban), Andhra Pradesh, India",
  "district": "Visakhapatnam (Urban)",
  "state": "Andhra Pradesh",
  "country": "India",
  "timestamp": "2025-10-16T09:03:17+05:30"
}
```

---

## Troubleshooting

### Geocoding 403 Forbidden

Symptom:

```
Location API Response Status: 403
Error fetching location: API returned status 403: { "message":"Forbidden" }
```

Causes & fixes:

1. Missing `User-Agent` header — some geocoding providers block unknown clients. `utils/location.go` sets `User-Agent: Go-FestivalWeather/1.0`. `loc.go` also sets it in the current version. If your calls are missing this header, add it:

```go
req.Header.Set("User-Agent", "YourAppName/1.0 (your-email@example.com)")
```

2. Provider requires an API key — if so, you'll need to pass the key either as a query parameter or HTTP header. E.g., add:

```go
req.Header.Set("Authorization", "Bearer <API_KEY>")
```

or append `?key=<API_KEY>` to the URL depending on provider docs.

3. IP-based blocking or rate limits — try from a different network, or check provider console for blocked requests.

If you continue to get 403, capture the full response body and provider request logs (if available) and check the provider's documentation.

### Build errors: "found packages utils and main in ..."

Go requires that all files in the same folder use the same package declaration. The `utils` folder must declare `package utils`. Top-level CLI files should be `package main`. If you moved files around, verify each file's `package` line.

### Duplicate `main` errors when running `go run` on multiple files

If you run `go run .` and multiple files declare `package main` with a `main()` function, there could be conflicts. Run single-file commands like `go run loc.go` to isolate.

---

## Development notes and tips

- When adding credentials, prefer environment variables and do not commit them to the repo. Use PowerShell `$env:KEY = "..."` for local testing.
- Use logging liberally when calling external services to capture status codes and response bodies for debugging.
- If you add new helper functions into `utils`, keep exported names capitalized (e.g., `FetchSomething`) and keep the package documented.

---

## Next steps and optional improvements

- Add unit tests (Go `testing` package) for `parseTiming`, `detectProductCategory`, and other logic.
- Add config support via a `config.json` or environment-aware loader.
- Replace mocked or private endpoints with official provider SDKs if available.

---

## License & credits

This project is private/internal example code. Replace or remove any hard-coded keys before publishing.

---

If you want, I can also:

# Notification + Weather Server — README

This repository contains a small Go server that builds slot-based push-notification payloads for a food/restaurant scenario. It integrates with:

- a local weather API (default: http://localhost:8080/weather)
- a geocoding service (MapTiler-style)
- a product catalog API (tenant-scoped)
- an AI agent endpoint used to generate notification text (optional)

Repository layout (this project contains only these files/folders):

```
weatherkit-server/
  ├─ server/            # auxiliary example (contains main1.go and keys)
  ├─ main.go            # primary HTTP server / example runner (entrypoint)
  ├─ data.go            # helper functions (weather, geocoding, product fetch, AI prompt)
  ├─ README.md          # this file
```

This README will only refer to the files above — no other files were created or modified.

## Requirements

- Go 1.20+ installed and on PATH. Verify with:

```powershell
go version
```

- Network access to any external endpoints you plan to call (product API, geocoding, AI agent) or run local mocks for those endpoints.

## Quick start — run the server (PowerShell)

All commands below assume you're in the `weatherkit-server` directory in PowerShell.

1) Development run (no build):

```powershell
# Run the main server (explicit files to avoid accidentally running other mains)
go run main.go data.go
```

2) Build a binary and run:

```powershell
go build -o notif.exe main.go data.go
.\notif.exe
```

3) Change server port (example):

```powershell
$env:PORT = "8082";
go run main.go data.go
```

Notes:
- Running `go run .` may pick up other `package main` files (for example `server/main1.go`) and cause duplicate `main` errors. To avoid that, pass the specific files you want to run as shown above.

## Configuration (environment variables)

The code contains defaults. Prefer setting these env vars in development instead of editing source.

Recommended environment variables (PowerShell example):

```powershell
# Geocoding / MapTiler key (if your provider requires a key)
$env:MAPTILER_KEY = "your_maptiler_key"

# Local weather API URL (if different)
$env:LOCAL_WEATHER_API_URL = "http://localhost:8080/weather"

# Server port (default is 8081)
$env:PORT = "8081"

# Optional DB credentials for festival lookup (if used)
$env:DB_HOST = ""
$env:DB_PORT = ""
$env:DB_USER = ""
$env:DB_PASSWORD = ""
$env:DB_NAME = ""

# Optional AI agent config
$env:DIGITALOCEAN_AGENT_ENDPOINT = "https://..."
$env:DIGITALOCEAN_ACCESS_KEY = "..."
```

If you don't set DB or AI env vars, the code will generally continue and return empty/placeholder data for those features.

## API: /generate

POST http://localhost:<PORT>/generate (default PORT is 8081)

Request JSON shape (the server expects a structure similar to this):

```json
{
  "latitude": 17.6868,
  "longitude": 83.2185,
  "tenant_id": "tenant123",
  "frequency": 6,
  "selected_slots": ["evening", "night"]
}
```

Example PowerShell call:

```powershell
$payload = @{
  latitude = 17.6868
  longitude = 83.2185
  tenant_id = 'tenant123'
  frequency = 6
  selected_slots = @('evening','night')
} | ConvertTo-Json -Depth 6

Invoke-RestMethod -Uri http://localhost:8081/generate -Method Post -Body $payload -ContentType 'application/json'
```

The response is a JSON payload containing slots, suggested products, weather, location strings, and a timestamp.

## Troubleshooting (practical tips)

- Geocoding returns 403 (Forbidden):
  - Ensure you set a valid `MAPTILER_KEY` if your geocoding provider requires one.
  - Ensure the request includes a sensible `User-Agent` header; some providers block unknown clients. If needed, add a header in `data.go`'s request code like:

    ```go
    req.Header.Set("User-Agent", "NotificationService/1.0 (you@example.com)")
    ```

  - Check provider rate limits or IP blocking.

- Build error: "found packages utils and main" or "main redeclared":
  - Run only the specific files you want (for example `go run main.go data.go`) instead of `go run .` which can include `server/main1.go`.

- Local weather API unreachable:
  - Set `LOCAL_WEATHER_API_URL` to a reachable endpoint or run a simple mock on port 8080.

## Files of interest

- `main.go` — primary server / example runner. Starts the HTTP server and orchestrates calls to helpers in `data.go`.
- `data.go` — network helpers and business logic: fetches weather, performs geocoding, calls the product API, and builds AI prompts.
- `server/main1.go` — an auxiliary example; avoid running `go run .` when you only want the primary server.

## Development notes

- Prefer environment variables for credentials — do not commit secrets.
- If you modify or add helper files, keep packages consistent (top-level CLI files should be `package main`, helpers can use other packages if placed in subfolders).

## Next steps I can help with (optional)

- Replace any hard-coded keys in `data.go` to read from environment variables.
- Add a small `dev-setup.ps1` that exports common env vars for development.
- Add a lightweight mock server for product responses so you can test `/generate` without external dependencies.

If you want one of the above, tell me which one and I'll make only the requested change (I will not add or modify any other files without your permission).
