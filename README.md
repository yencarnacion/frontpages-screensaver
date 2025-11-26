## Frontpages Screensaver

This is a small HTTP server that displays newspaper front pages as a fullscreen "screensaver" web app.

### Layout

- **main.go**: CLI entrypoint; parses the upstream API base URL, loads config, and starts the HTTP server.
- **config.go**: Loads `config.yaml` (with sensible defaults if missing) and validates screensaver settings.
- **api_client.go**: Thin client for the upstream frontpages API and logic to load the latest cached front pages.
- **server.go**: HTTP handlers that serve the embedded frontend and the `/api/screensaver/frontpages` JSON API.
- **static/index.html**: Minimal single-page app that rotates through images with keyboard controls.

### Configuration

`config.yaml` (optional; defaults are shown below):

```yaml
screensaver:
  host: 0.0.0.0
  port: 8090
  rotation_seconds: 60
```

Behavior:

- If `config.yaml` is **missing**, the program logs a warning and uses the above defaults.
- If `config.yaml` **exists but is unreadable or invalid**, startup fails with an error.

### Building and running

From this directory:

```bash
go mod tidy          # ensure dependencies (yaml.v3) are present
go build -o screensaver
```

Run the server, passing the upstream frontpages API base URL (without a trailing slash, though the program will trim it if present):

```bash
./screensaver https://example.com/frontpages
```

By default it listens on `0.0.0.0:8090`. Visit:

- `http://localhost:8090/` — fullscreen screensaver UI
- `http://localhost:8090/api/screensaver/frontpages` — JSON API used by the frontend, with `X-Rotation-Seconds` header


