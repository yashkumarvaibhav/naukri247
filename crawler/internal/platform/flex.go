package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"strconv"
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
	t := time.UnixMilli(n).UTC()
	return &t
}

// ParsePostedOn reads Workday's relative "Posted 3 Days Ago" text.
func ParsePostedOn(s string, now time.Time) *time.Time {
	if t := ParseTime(s); t != nil {
		return t
	}
	low := strings.ToLower(s)
	switch {
	case strings.Contains(low, "today"):
		t := now.UTC()
		return &t
	case strings.Contains(low, "yesterday"):
		t := now.UTC().AddDate(0, 0, -1)
		return &t
	}
	fields := strings.Fields(low)
	for i, f := range fields {
		if n, err := strconv.Atoi(strings.TrimSuffix(f, "+")); err == nil && i+1 < len(fields) && strings.HasPrefix(fields[i+1], "day") {
			t := now.UTC().AddDate(0, 0, -n)
			return &t
		}
	}
	return nil
}
