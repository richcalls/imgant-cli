// Package client is a thin HTTP client for the ImgAnt API.
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// UploadResult is the subset of the API response we expose to callers.
type UploadResult struct {
	URL        string `json:"url"`
	StorageKey string `json:"storage_key"`
	Markdown   string `json:"markdown"`
	HTML       string `json:"html"`
	BBCode     string `json:"bbcode"`
	Size       int64  `json:"size"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
	MimeType   string `json:"mime_type,omitempty"`
}

type Album struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Client talks to the ImgAnt API using an X-API-Key.
type Client struct {
	endpoint string
	apiKey   string
	http     *http.Client
}

// New constructs a Client. Endpoint must include scheme.
func New(endpoint, apiKey string) *Client {
	return &Client{
		endpoint: endpoint,
		apiKey:   apiKey,
		http: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

// rawUploadResponse mirrors the actual server payload from POST /api/v1/api-upload.
type rawUploadResponse struct {
	Success bool `json:"success"`
	Data    struct {
		ID         string `json:"id"`
		Link       string `json:"link"`
		Deletehash string `json:"deletehash"`
	} `json:"data"`
	Image struct {
		ID         int    `json:"id"`
		URL        string `json:"url"`
		OriginURL  string `json:"origin_url"`
		StorageKey string `json:"storage_key"`
		MimeType   string `json:"mime_type"`
		Width      int    `json:"width"`
		Height     int    `json:"height"`
		SizeBytes  int64  `json:"size_bytes"`
	} `json:"image"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type rawAlbumListResponse struct {
	Items []Album `json:"items"`
}

// Upload posts a single file to /api/v1/api-upload.
func (c *Client) Upload(filePath, albumName string) (*UploadResult, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("api key is not configured: run `imgant config set-key <KEY>` or set IMGANT_API_KEY")
	}

	var targetAlbum *Album
	if normalizeAlbumName(albumName) != "" {
		resolvedAlbum, err := c.ResolveAlbumByName(albumName)
		if err != nil {
			return nil, err
		}
		targetAlbum = resolvedAlbum
	}

	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat file: %w", err)
	}
	if stat.IsDir() {
		return nil, fmt.Errorf("%s is a directory, expected a file", filePath)
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return nil, fmt.Errorf("create form file: %w", err)
	}
	if _, err := io.Copy(part, f); err != nil {
		return nil, fmt.Errorf("buffer file: %w", err)
	}
	if targetAlbum != nil {
		if err := writer.WriteField("album_id", strconv.Itoa(targetAlbum.ID)); err != nil {
			return nil, fmt.Errorf("set album id: %w", err)
		}
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("close multipart writer: %w", err)
	}

	endpoint, err := url.JoinPath(c.endpoint, "/api/v1/api-upload")
	if err != nil {
		return nil, fmt.Errorf("build endpoint: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, endpoint, body)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("User-Agent", "imgant-cli")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var e errorResponse
		_ = json.Unmarshal(respBody, &e)
		if e.Error != "" {
			return nil, fmt.Errorf("upload failed (%d): %s", resp.StatusCode, e.Error)
		}
		return nil, fmt.Errorf("upload failed (%d): %s", resp.StatusCode, string(respBody))
	}

	var raw rawUploadResponse
	if err := json.Unmarshal(respBody, &raw); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	if !raw.Success || raw.Data.Link == "" {
		return nil, fmt.Errorf("upload returned no link: %s", string(respBody))
	}

	link := raw.Data.Link
	size := raw.Image.SizeBytes
	if size == 0 {
		size = stat.Size()
	}
	storageKey := raw.Image.StorageKey
	if storageKey == "" {
		storageKey = raw.Data.ID
	}

	return &UploadResult{
		URL:        link,
		StorageKey: storageKey,
		Markdown:   fmt.Sprintf("![](%s)", link),
		HTML:       fmt.Sprintf("<img src=%q />", link),
		BBCode:     fmt.Sprintf("[img]%s[/img]", link),
		Size:       size,
		Width:      raw.Image.Width,
		Height:     raw.Image.Height,
		MimeType:   raw.Image.MimeType,
	}, nil
}

func (c *Client) ListAlbums() ([]Album, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("api key is not configured: run `imgant config set-key <KEY>` or set IMGANT_API_KEY")
	}

	endpoint, err := url.JoinPath(c.endpoint, "/api/v1/api-albums")
	if err != nil {
		return nil, fmt.Errorf("build albums endpoint: %w", err)
	}

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build albums request: %w", err)
	}
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("User-Agent", "imgant-cli")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send albums request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read albums response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var e errorResponse
		_ = json.Unmarshal(respBody, &e)
		if e.Error != "" {
			return nil, fmt.Errorf("list albums failed (%d): %s", resp.StatusCode, e.Error)
		}
		return nil, fmt.Errorf("list albums failed (%d): %s", resp.StatusCode, string(respBody))
	}

	var raw rawAlbumListResponse
	if err := json.Unmarshal(respBody, &raw); err != nil {
		return nil, fmt.Errorf("parse albums response: %w", err)
	}
	if raw.Items == nil {
		return []Album{}, nil
	}
	return raw.Items, nil
}

func (c *Client) ResolveAlbumByName(albumName string) (*Album, error) {
	targetName := strings.TrimSpace(albumName)
	normalizedTarget := normalizeAlbumName(targetName)
	if normalizedTarget == "" {
		return nil, fmt.Errorf("album name cannot be empty")
	}

	albums, err := c.ListAlbums()
	if err != nil {
		return nil, err
	}

	matches := make([]Album, 0, 1)
	for _, item := range albums {
		if normalizeAlbumName(item.Name) == normalizedTarget {
			matches = append(matches, item)
		}
	}

	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("album %q was not found in accessible albums", targetName)
	case 1:
		return &matches[0], nil
	default:
		sort.Slice(matches, func(i, j int) bool {
			if matches[i].Name == matches[j].Name {
				return matches[i].ID < matches[j].ID
			}
			return matches[i].Name < matches[j].Name
		})
		return nil, fmt.Errorf("album name %q is ambiguous across accessible albums; rename duplicates in ImgAnt and try again", targetName)
	}
}

func normalizeAlbumName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
