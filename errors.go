package feed

import "errors"

// Common errors
var (
	ErrMissingTitle       = errors.New("feed title is required")
	ErrMissingDescription = errors.New("feed description is required")
	ErrMissingLink        = errors.New("feed link is required")
	ErrMissingItemTitle   = errors.New("item title is required")
	ErrMissingItemLink    = errors.New("item link is required")
	ErrInvalidURL         = errors.New("invalid URL format")
	ErrInvalidDate        = errors.New("invalid date format")
	ErrEmptyFeed          = errors.New("feed contains no items")
	ErrMissingItemID      = errors.New("item id is required")
	ErrMissingItemContent = errors.New("item content_html or content_text is required")
	ErrDuplicateItemID    = errors.New("item id must be unique")
	ErrInvalidHub         = errors.New("hub type and url are required")
	ErrJSONFeedNextURL    = errors.New("next_url must not be the same as feed_url")
)
