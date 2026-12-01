package feed

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// JSONFeedVersion is the JSON Feed 1.1 version URL.
const JSONFeedVersion = "https://jsonfeed.org/version/1.1"

// JSONFeedMIMEType is the media type publishers should use for a JSON Feed.
const JSONFeedMIMEType = "application/feed+json"

type jsonFeedDocument struct {
	Version     string       `json:"version"`
	Title       string       `json:"title"`
	HomePageURL string       `json:"home_page_url,omitempty"`
	FeedURL     string       `json:"feed_url,omitempty"`
	Description string       `json:"description,omitempty"`
	UserComment string       `json:"user_comment,omitempty"`
	NextURL     string       `json:"next_url,omitempty"`
	Icon        string       `json:"icon,omitempty"`
	Favicon     string       `json:"favicon,omitempty"`
	Authors     []jsonAuthor `json:"authors,omitempty"`
	Language    string       `json:"language,omitempty"`
	Expired     *bool        `json:"expired,omitempty"`
	Hubs        []jsonHub    `json:"hubs,omitempty"`
	Items       []jsonItem   `json:"items"`
}

type jsonAuthor struct {
	Name   string `json:"name,omitempty"`
	URL    string `json:"url,omitempty"`
	Avatar string `json:"avatar,omitempty"`
}

type jsonHub struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type jsonItem struct {
	ID            string           `json:"id"`
	URL           string           `json:"url,omitempty"`
	ExternalURL   string           `json:"external_url,omitempty"`
	Title         string           `json:"title,omitempty"`
	ContentHTML   string           `json:"content_html,omitempty"`
	ContentText   string           `json:"content_text,omitempty"`
	Summary       string           `json:"summary,omitempty"`
	Image         string           `json:"image,omitempty"`
	BannerImage   string           `json:"banner_image,omitempty"`
	DatePublished string           `json:"date_published,omitempty"`
	DateModified  string           `json:"date_modified,omitempty"`
	Authors       []jsonAuthor     `json:"authors,omitempty"`
	Tags          []string         `json:"tags,omitempty"`
	Language      string           `json:"language,omitempty"`
	Attachments   []jsonAttachment `json:"attachments,omitempty"`
}

type jsonAttachment struct {
	URL               string `json:"url"`
	MIMEType          string `json:"mime_type"`
	Title             string `json:"title,omitempty"`
	SizeInBytes       int    `json:"size_in_bytes,omitempty"`
	DurationInSeconds int    `json:"duration_in_seconds,omitempty"`
}

// JSONFeed renders the feed as JSON Feed 1.1.
// The result uses application/feed+json and UTF-8.
func (f *Feed) JSONFeed() ([]byte, error) {
	if err := f.Validate(); err != nil {
		return nil, err
	}
	if f.nextURL != "" && f.nextURL == f.feedURL {
		return nil, ErrJSONFeedNextURL
	}

	doc := jsonFeedDocument{
		Version:     JSONFeedVersion,
		Title:       f.title,
		HomePageURL: f.link,
		FeedURL:     f.feedURL,
		Description: f.description,
		UserComment: f.userComment,
		NextURL:     f.nextURL,
		Favicon:     f.favicon,
		Language:    f.language,
		Expired:     f.expired,
		Items:       make([]jsonItem, 0, len(f.items)),
	}
	if f.image != nil && f.image.URL != "" {
		doc.Icon = f.image.URL
	}
	if author := jsonAuthorFromString(f.managingEditor); author != nil {
		doc.Authors = []jsonAuthor{*author}
	}
	for _, hub := range f.hubs {
		if hub.Type == "" || hub.URL == "" {
			return nil, ErrInvalidHub
		}
		doc.Hubs = append(doc.Hubs, jsonHub{Type: hub.Type, URL: hub.URL})
	}

	seen := make(map[string]struct{}, len(f.items))
	for _, item := range f.items {
		rendered, err := renderJSONItem(item)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[rendered.ID]; ok {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateItemID, rendered.ID)
		}
		seen[rendered.ID] = struct{}{}
		doc.Items = append(doc.Items, rendered)
	}

	body, err := marshalJSON(doc)
	if err != nil {
		return nil, err
	}
	if len(f.customElements) == 0 && !itemsHaveExtensions(f.items) {
		return body, nil
	}

	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	applyExtensions(payload, f.customElements)
	if items, ok := payload["items"].([]any); ok {
		for i, raw := range items {
			entry, ok := raw.(map[string]any)
			if !ok || i >= len(f.items) {
				continue
			}
			applyExtensions(entry, f.items[i].CustomElements)
			items[i] = entry
		}
		payload["items"] = items
	}
	return marshalJSON(payload)
}

func renderJSONItem(item Item) (jsonItem, error) {
	id := item.GUID
	if id == "" {
		id = item.Link
	}
	if id == "" {
		return jsonItem{}, ErrMissingItemID
	}

	contentHTML, contentText := itemContent(item)
	if contentHTML == "" && contentText == "" {
		return jsonItem{}, ErrMissingItemContent
	}

	rendered := jsonItem{
		ID:            id,
		URL:           item.Link,
		ExternalURL:   firstNonEmpty(item.ExternalURL, sourceURL(item.Source)),
		Title:         item.Title,
		ContentHTML:   contentHTML,
		ContentText:   contentText,
		Summary:       firstNonEmpty(item.Summary, item.ITunesSummary),
		BannerImage:   item.BannerImage,
		DatePublished: formatRFC3339Date(item.PubDate),
		DateModified:  formatRFC3339Date(itemModified(item)),
		Tags:          item.Categories,
		Language:      itemLanguage(item),
	}
	if len(item.Images) > 0 {
		rendered.Image = item.Images[0].URL
	}
	if author := jsonAuthorFromString(item.Author); author != nil {
		rendered.Authors = []jsonAuthor{*author}
	}
	rendered.Attachments = itemAttachments(item)
	return rendered, nil
}

func itemContent(item Item) (html, text string) {
	description := item.Description
	if looksLikeHTML(description) {
		html = description
		text = item.ContentText
		return html, text
	}
	if item.ContentText != "" {
		return "", item.ContentText
	}
	return "", description
}

func looksLikeHTML(value string) bool {
	return strings.Contains(value, "<") && strings.Contains(value, ">")
}

func itemModified(item Item) time.Time {
	if !item.DateModified.IsZero() {
		return item.DateModified
	}
	if item.DCTerms != nil {
		return item.DCTerms.Date
	}
	return time.Time{}
}

func itemLanguage(item Item) string {
	if item.Language != "" {
		return item.Language
	}
	if item.DCTerms != nil {
		return item.DCTerms.Language
	}
	return ""
}

func sourceURL(source *Source) string {
	if source == nil {
		return ""
	}
	return source.URL
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func itemAttachments(item Item) []jsonAttachment {
	var enclosures []Enclosure
	if item.Enclosure != nil {
		enclosures = append(enclosures, *item.Enclosure)
	}
	for _, enclosure := range item.Enclosures {
		if item.Enclosure != nil && enclosure.URL == item.Enclosure.URL {
			continue
		}
		enclosures = append(enclosures, enclosure)
	}

	attachments := make([]jsonAttachment, 0, len(enclosures))
	for i, enclosure := range enclosures {
		if enclosure.URL == "" || enclosure.Type == "" {
			continue
		}
		attachment := jsonAttachment{
			URL:         enclosure.URL,
			MIMEType:    enclosure.Type,
			Title:       enclosure.Title,
			SizeInBytes: parseByteSize(enclosure.Length),
		}
		if enclosure.DurationSeconds > 0 {
			attachment.DurationInSeconds = enclosure.DurationSeconds
		} else if i == 0 {
			attachment.DurationInSeconds = parseDurationSeconds(item.ITunesDuration)
		}
		attachments = append(attachments, attachment)
	}
	return attachments
}

func parseByteSize(length string) int {
	size, err := strconv.Atoi(strings.TrimSpace(length))
	if err != nil || size <= 0 {
		return 0
	}
	return size
}

func parseDurationSeconds(value string) int {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(value); err == nil && seconds > 0 {
		return seconds
	}
	parts := strings.Split(value, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0
	}
	total := 0
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return 0
		}
		total = total*60 + n
	}
	return total
}

func jsonAuthorFromString(value string) *jsonAuthor {
	parsed := parseAuthor(value)
	if parsed == nil {
		return nil
	}
	author := jsonAuthor{Name: parsed.Name}
	if parsed.Email != "" {
		author.URL = "mailto:" + parsed.Email
	}
	if author.Name == "" && author.URL == "" {
		return nil
	}
	return &author
}

func itemsHaveExtensions(items []Item) bool {
	for _, item := range items {
		if len(item.CustomElements) > 0 {
			return true
		}
	}
	return false
}

func applyExtensions(target map[string]any, elements map[string]interface{}) {
	for key, value := range elements {
		if !extensionKeyOK(key) {
			continue
		}
		target[key] = value
	}
}

func extensionKeyOK(key string) bool {
	if len(key) < 2 || key[0] != '_' || strings.Contains(key, ".") {
		return false
	}
	letter := key[1]
	return (letter >= 'A' && letter <= 'Z') || (letter >= 'a' && letter <= 'z')
}

func marshalJSON(value any) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
