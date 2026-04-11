package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUploadResolvesAlbumName(t *testing.T) {
	t.Helper()

	var albumID string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/api-albums":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"id": 42, "name": "Release Assets"},
				},
			})
		case "/api/v1/api-upload":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Fatalf("parse multipart form: %v", err)
			}
			albumID = r.FormValue("album_id")
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": map[string]any{
					"id":   "images/test.png",
					"link": "https://cdn.imgant.test/images/test.png",
				},
				"image": map[string]any{
					"storage_key": "images/test.png",
					"size_bytes":  12,
				},
			})
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	filePath := filepath.Join(t.TempDir(), "shot.png")
	if err := os.WriteFile(filePath, []byte("fake-image"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	client := New(server.URL, "test-key")
	result, err := client.Upload(filePath, "release assets")
	if err != nil {
		t.Fatalf("upload: %v", err)
	}

	if albumID != "42" {
		t.Fatalf("expected album_id 42, got %q", albumID)
	}
	if result.URL != "https://cdn.imgant.test/images/test.png" {
		t.Fatalf("unexpected upload url %q", result.URL)
	}
}

func TestResolveAlbumByNameReturnsNotFound(t *testing.T) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": []map[string]any{
				{"id": 1, "name": "Design"},
			},
		})
	}))
	defer server.Close()

	client := New(server.URL, "test-key")
	_, err := client.ResolveAlbumByName("Release Assets")
	if err == nil {
		t.Fatal("expected not found error")
	}
	if !strings.Contains(err.Error(), "was not found") {
		t.Fatalf("expected not found error, got %v", err)
	}
}

func TestResolveAlbumByNameReturnsAmbiguous(t *testing.T) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": []map[string]any{
				{"id": 1, "name": "Release Assets"},
				{"id": 2, "name": "release assets"},
			},
		})
	}))
	defer server.Close()

	client := New(server.URL, "test-key")
	_, err := client.ResolveAlbumByName("Release Assets")
	if err == nil {
		t.Fatal("expected ambiguous error")
	}
	if !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("expected ambiguous error, got %v", err)
	}
}
