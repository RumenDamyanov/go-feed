package feed

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestJSONFeed(t *testing.T) {
	published := time.Date(2026, 3, 1, 15, 4, 5, 0, time.UTC)
	modified := published.Add(2 * time.Hour)
	expired := false

	f := New()
	f.SetTitle("My Example Feed").
		SetDescription("Posts from the example site").
		SetLink("https://example.org/").
		SetFeedURL("https://example.org/feed.json").
		SetLanguage("en-US").
		SetFavicon("https://example.org/favicon.png").
		SetUserComment("This is a JSON Feed.").
		SetNextURL("https://example.org/feed.json?page=2").
		SetExpired(expired).
		SetImage(Image{URL: "https://example.org/icon.png"}).
		SetManagingEditor("editor@example.org (Example Editor)").
		SetHubs([]Hub{{Type: "WebSub", URL: "https://example.org/hub"}}).
		AddCustomElement("_example", map[string]any{"about": "https://example.org/ext"})

	f.AddItem(Item{
		Title:        "Hello",
		Description:  "<p>Hello, world!</p>",
		ContentText:  "Hello, world!",
		Summary:      "A greeting",
		Link:         "https://example.org/hello",
		GUID:         "https://example.org/hello",
		Author:       "ada@example.org (Ada)",
		PubDate:      published,
		DateModified: modified,
		Categories:   []string{"greetings"},
		Language:     "en",
		ExternalURL:  "https://example.org/elsewhere",
		BannerImage:  "https://example.org/banner.jpg",
		Images:       []Image{{URL: "https://example.org/hello.jpg"}},
		Enclosure: &Enclosure{
			URL:             "https://example.org/hello.mp3",
			Length:          "2048",
			Type:            "audio/mpeg",
			Title:           "Audio",
			DurationSeconds: 95,
		},
		CustomElements: map[string]interface{}{
			"_item": map[string]any{"featured": true},
			"plain": "ignored",
		},
	})

	body, err := f.JSONFeed()
	if err != nil {
		t.Fatalf("JSONFeed() error = %v", err)
	}

	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatalf("JSONFeed() produced invalid JSON: %v\n%s", err, body)
	}

	if doc["version"] != JSONFeedVersion {
		t.Errorf("version = %v", doc["version"])
	}
	if doc["title"] != "My Example Feed" {
		t.Errorf("title = %v", doc["title"])
	}
	if doc["home_page_url"] != "https://example.org/" {
		t.Errorf("home_page_url = %v", doc["home_page_url"])
	}
	if doc["feed_url"] != "https://example.org/feed.json" {
		t.Errorf("feed_url = %v", doc["feed_url"])
	}
	if doc["language"] != "en-US" {
		t.Errorf("language = %v", doc["language"])
	}
	if doc["icon"] != "https://example.org/icon.png" {
		t.Errorf("icon = %v", doc["icon"])
	}
	if doc["favicon"] != "https://example.org/favicon.png" {
		t.Errorf("favicon = %v", doc["favicon"])
	}
	if doc["expired"] != false {
		t.Errorf("expired = %v", doc["expired"])
	}
	if _, ok := doc["author"]; ok {
		t.Error("JSON Feed 1.1 should use authors, not author")
	}

	authors, _ := doc["authors"].([]any)
	if len(authors) != 1 {
		t.Fatalf("authors = %#v", doc["authors"])
	}
	author := authors[0].(map[string]any)
	if author["name"] != "Example Editor" || author["url"] != "mailto:editor@example.org" {
		t.Errorf("feed author = %#v", author)
	}

	hubs, _ := doc["hubs"].([]any)
	if len(hubs) != 1 {
		t.Fatalf("hubs = %#v", doc["hubs"])
	}

	ext, _ := doc["_example"].(map[string]any)
	if ext["about"] != "https://example.org/ext" {
		t.Errorf("_example = %#v", doc["_example"])
	}

	items, _ := doc["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("items = %#v", items)
	}
	entry := items[0].(map[string]any)
	if entry["id"] != "https://example.org/hello" {
		t.Errorf("id = %v", entry["id"])
	}
	if entry["content_html"] != "<p>Hello, world!</p>" {
		t.Errorf("content_html = %v", entry["content_html"])
	}
	if strings.Contains(string(body), `\u003c`) {
		t.Error("HTML should not be escaped")
	}
	if entry["content_text"] != "Hello, world!" {
		t.Errorf("content_text = %v", entry["content_text"])
	}
	if entry["summary"] != "A greeting" {
		t.Errorf("summary = %v", entry["summary"])
	}
	if entry["date_published"] != "2026-03-01T15:04:05Z" {
		t.Errorf("date_published = %v", entry["date_published"])
	}
	if entry["date_modified"] != "2026-03-01T17:04:05Z" {
		t.Errorf("date_modified = %v", entry["date_modified"])
	}
	if entry["image"] != "https://example.org/hello.jpg" {
		t.Errorf("image = %v", entry["image"])
	}
	if entry["banner_image"] != "https://example.org/banner.jpg" {
		t.Errorf("banner_image = %v", entry["banner_image"])
	}
	if entry["external_url"] != "https://example.org/elsewhere" {
		t.Errorf("external_url = %v", entry["external_url"])
	}
	if entry["language"] != "en" {
		t.Errorf("language = %v", entry["language"])
	}

	attachments, _ := entry["attachments"].([]any)
	if len(attachments) != 1 {
		t.Fatalf("attachments = %#v", entry["attachments"])
	}
	attachment := attachments[0].(map[string]any)
	if attachment["mime_type"] != "audio/mpeg" || attachment["size_in_bytes"] != float64(2048) || attachment["duration_in_seconds"] != float64(95) {
		t.Errorf("attachment = %#v", attachment)
	}

	itemExt, _ := entry["_item"].(map[string]any)
	if itemExt["featured"] != true {
		t.Errorf("_item = %#v", entry["_item"])
	}
	if _, ok := entry["plain"]; ok {
		t.Error("extension keys must start with an underscore")
	}
}

func TestJSONFeedPlainTextAndDuration(t *testing.T) {
	f := New()
	f.SetTitle("Notes").
		SetDescription("Short notes").
		SetLink("https://example.org/")

	f.AddItem(Item{
		Description:    "Just plain text",
		Link:           "https://example.org/note",
		ITunesDuration: "1:02:03",
		Enclosure: &Enclosure{
			URL:  "https://example.org/note.mp3",
			Type: "audio/mpeg",
		},
	})

	body, err := f.JSONFeed()
	if err != nil {
		t.Fatalf("JSONFeed() error = %v", err)
	}

	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatal(err)
	}
	entry := doc["items"].([]any)[0].(map[string]any)
	if _, ok := entry["content_html"]; ok {
		t.Error("plain text should not be emitted as content_html")
	}
	if entry["content_text"] != "Just plain text" {
		t.Errorf("content_text = %v", entry["content_text"])
	}
	if entry["id"] != "https://example.org/note" {
		t.Errorf("id fell back incorrectly: %v", entry["id"])
	}
	attachment := entry["attachments"].([]any)[0].(map[string]any)
	if attachment["duration_in_seconds"] != float64(3723) {
		t.Errorf("duration = %v", attachment["duration_in_seconds"])
	}
}

func TestJSONFeedValidation(t *testing.T) {
	f := New()
	if _, err := f.JSONFeed(); !errors.Is(err, ErrMissingTitle) {
		t.Fatalf("missing title error = %v", err)
	}

	f.SetTitle("Feed").SetDescription("About").SetLink("https://example.org/").SetFeedURL("https://example.org/feed.json").SetNextURL("https://example.org/feed.json")
	if _, err := f.JSONFeed(); !errors.Is(err, ErrJSONFeedNextURL) {
		t.Fatalf("next_url error = %v", err)
	}

	f.SetNextURL("")
	f.AddItem(Item{Description: "No id"})
	if _, err := f.JSONFeed(); !errors.Is(err, ErrMissingItemID) {
		t.Fatalf("missing id error = %v", err)
	}

	f.items = nil
	f.AddItem(Item{GUID: "1"})
	if _, err := f.JSONFeed(); !errors.Is(err, ErrMissingItemContent) {
		t.Fatalf("missing content error = %v", err)
	}

	f.items = nil
	f.AddItem(Item{GUID: "same", Description: "One"})
	f.AddItem(Item{GUID: "same", Description: "Two"})
	if _, err := f.JSONFeed(); !errors.Is(err, ErrDuplicateItemID) {
		t.Fatalf("duplicate id error = %v", err)
	}

	f.items = nil
	f.SetHubs([]Hub{{Type: "WebSub"}})
	f.AddItem(Item{GUID: "1", Description: "One"})
	if _, err := f.JSONFeed(); !errors.Is(err, ErrInvalidHub) {
		t.Fatalf("hub error = %v", err)
	}
}
