# imgant

Command line client for [ImgAnt](https://imgant.com) image hosting.

Designed to be ergonomic for both humans and AI agents — single-purpose subcommands, scriptable JSON output, and `X-API-Key` auth (no OAuth dance).

> Looking for the AI / MCP integration? See [richcalls/imgant-mcp](https://github.com/richcalls/imgant-mcp).

## Install

### Homebrew (recommended, coming soon)

```bash
brew install richcalls/tap/imgant
```

### Go install

```bash
go install github.com/richcalls/imgant-cli/cmd/imgant@latest
```

### Pre-built binaries

Download from the [Releases page](https://github.com/richcalls/imgant-cli/releases).

## Quick start

```bash
# 1. Generate an API key on https://imgant.com (Account → API Keys)
imgant config set-key sk_xxxxxxxx

# 2. Upload
imgant upload ./screenshot.png
# → https://imgant.example.com/2026/04/09/abc.png

# 3. Output formats for different contexts
imgant upload ./a.png --format markdown    # ![](https://...)
imgant upload ./a.png --format html        # <img src="..." />
imgant upload ./a.png --format bbcode      # [img]...[/img]
imgant upload ./a.png --json               # full structured response
imgant upload ./a.png --album "Blog Posts" # upload directly into a named album
```

## Configuration

Config lives at `~/.imgant/config.json` (mode `0600`).

| Source | Variable | Notes |
|---|---|---|
| Env var | `IMGANT_API_KEY` | Highest precedence |
| Env var | `IMGANT_ENDPOINT` | Override base URL |
| File | `api_key` | Set via `imgant config set-key` |
| File | `endpoint` | Set via `imgant config set-endpoint` |
| File | `default_format` | Default `url`, falls back if `--format` is not given |

```bash
imgant config show           # print resolved config (api key is masked)
imgant config set-key <KEY>
imgant config set-endpoint https://api.imgant.com
```

## API reference (X-API-Key endpoints)

The ImgAnt backend exposes six endpoints to API key holders. The CLI currently
wraps the upload endpoint; the others are documented here for users who want to
script directly against the API.

When you use `imgant upload --album "<name>"`, the CLI first resolves the album
name through `GET /api/v1/api-albums`, then uploads with the matching album ID.
Album matching is case-insensitive and requires a unique accessible album name.

Base URL: `https://api.imgant.com`
Auth header: `X-API-Key: <your-key>`

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/api/v1/api-upload` | Upload an image (multipart `file`) |
| `GET` | `/api/v1/api-uploads` | List uploaded images |
| `GET` | `/api/v1/api-albums` | List albums |
| `DELETE` | `/api/v1/api-uploads/:id` | Delete an upload |
| `GET` | `/api/v1/api-account` | Current account profile |
| `GET` | `/api/v1/api-account/usage` | Storage / quota usage |

### Upload (raw curl)

```bash
curl -X POST https://api.imgant.com/api/v1/api-upload \
  -H "X-API-Key: $IMGANT_API_KEY" \
  -F "file=@./screenshot.png" \
  -F "album_id=123"
```

Successful response:

```json
{
  "success": true,
  "data": {
    "id": "2026/04/09/abc.png",
    "link": "https://cdn.imgant.com/2026/04/09/abc.png",
    "deletehash": "..."
  },
  "image": {
    "id": 123,
    "url": "https://cdn.imgant.com/2026/04/09/abc.png",
    "storage_key": "2026/04/09/abc.png",
    "size_bytes": 12345,
    "width": 800,
    "height": 600
  }
}
```

## Build from source

```bash
git clone https://github.com/richcalls/imgant-cli.git
cd imgant-cli
make build           # produces bin/imgant
```

## License

MIT — see [LICENSE](./LICENSE).
