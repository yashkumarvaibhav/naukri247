package platform

import (
	"bytes"
	"context"
	"encoding/json"

	"strings"
	"time"
)

type baseKey struct{}

// WithBaseURL points connectors at a test server. Production calls leave the default host.
func WithBaseURL(ctx context.Context, base string) context.Context {
	return context.WithValue(ctx, baseKey{}, strings.TrimRight(base, "/"))
}

// BaseURL returns the override from ctx or fallback.
func BaseURL(ctx context.Context, fallback string) string {
	if v, ok := ctx.Value(baseKey{}).(string); ok && v != "" {
		return v
	}
	return fallback
}

// FlexID accepts a JSON string or number.
type FlexID string

// UnmarshalJSON implements json.Unmarshaler.
func (f *FlexID) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*f = FlexID(s)
		return nil
	}
	*f = FlexID(string(b))
	return nil
}

// ParseTime parses an absolute publication time. Freshteam's public JobPosting
// datePosted looks like "2006-01-02 15:04:05 UTC". A year-1 sentinel, such as
// Keka's unpublished publishedOn, is not a publication date.
func ParseTime(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	for _, layout := range []string{
		time.RFC3339, time.RFC3339Nano, "2006-01-02", "2006-01-02T15:04:05.000Z",
		"2006-01-02 15:04:05 UTC",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			if t.Year() < 2 {
				return nil
			}
			return &t
		}
	}
	return nil
}

// ParseMillis parses a Unix millisecond timestamp.
func ParseMillis(n int64) *time.Time {
	if n <= 0 {
		return nil
	}
	return Publication(time.UnixMilli(n).UTC())
}

// ParsePostedOn deliberately ignores the crawl clock and approximate ages.
func ParsePostedOn(s string, _ time.Time) *time.Time {
	return PublicationTime(strings.TrimPrefix(strings.TrimSpace(s), "Posted "))
}
