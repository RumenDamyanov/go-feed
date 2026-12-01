package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.rumenx.com/feed"
)

func TestJSONHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/feed.json", nil)
	rec := httptest.NewRecorder()

	jsonHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != feed.JSONFeedMIMEType {
		t.Fatalf("content type = %q", got)
	}
	if !strings.Contains(rec.Body.String(), feed.JSONFeedVersion) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}
