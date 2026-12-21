package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServerEndpoints(t *testing.T) {
	h := NewHandler(Options{})

	// 1. GET /api/stacks
	req := httptest.NewRequest(http.MethodGet, "/api/stacks", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/stacks expected 200, got %d", rec.Code)
	}
	var stacksResp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &stacksResp); err != nil {
		t.Fatalf("invalid JSON from /api/stacks: %v", err)
	}
	if _, ok := stacksResp["languages"]; !ok {
		t.Fatalf("expected languages in /api/stacks response")
	}

	// 2. POST /api/preview
	payload := `{"projectName":"demo","language":"python","framework":"fastapi","database":"postgres","driver":"sqlalchemy","async":true,"features":{"auth":true,"user":true}}`
	req = httptest.NewRequest(http.MethodPost, "/api/preview", bytes.NewBufferString(payload))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/preview expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var prevResp struct {
		Files []PreviewFile `json:"files"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &prevResp); err != nil {
		t.Fatalf("invalid JSON from /api/preview: %v", err)
	}
	if len(prevResp.Files) == 0 {
		t.Fatalf("expected preview files, got 0")
	}

	// 3. POST /api/generate -> valid ZIP
	req = httptest.NewRequest(http.MethodPost, "/api/generate", bytes.NewBufferString(payload))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/generate expected 200, got %d", rec.Code)
	}
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatalf("invalid ZIP archive: %v", err)
	}
	if len(zr.File) == 0 {
		t.Fatalf("expected files inside ZIP archive")
	}
}
