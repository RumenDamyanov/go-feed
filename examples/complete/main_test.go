package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.rumenx.com/feed"
)

func TestJSONFeedHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/feed.json", nil)
	rec := httptest.NewRecorder()

	jsonFeedHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, feed.JSONFeedMIMEType) {
		t.Fatalf("content type = %q", got)
	}
	if !strings.Contains(rec.Body.String(), feed.JSONFeedVersion) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestDynamicJSONFeed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/feed?format=json", nil)
	rec := httptest.NewRecorder()

	dynamicFeedHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), feed.JSONFeedVersion) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}
