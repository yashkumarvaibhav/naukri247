package enterprise

import (
	"compress/flate"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
)

// SFPageIssue returns a safe board-line label. Policy stops and cancellations
// must propagate unchanged, even if a URL or robots error wraps a timeout.
func SFPageIssue(err error) string {
	var status *httpclient.StatusError
	var cooldown *httpclient.FamilyCooldownError
	var challenge *httpclient.ChallengeError
	var network net.Error
	var corrupt flate.CorruptInputError
	switch {
	case err == nil, errors.Is(err, context.Canceled), errors.Is(err, httpclient.ErrRobotsUnavailable),
		errors.Is(err, httpclient.ErrRobotsDisallowed), errors.Is(err, httpclient.ErrForbidden),
		errors.Is(err, httpclient.ErrRetriesExhausted), errors.Is(err, httpclient.ErrRetryAfterTooLong),
		errors.Is(err, httpclient.ErrCareerRequest), errors.Is(err, httpclient.ErrCurlUnavailable),
		errors.As(err, &challenge), errors.As(err, &cooldown):
		return ""
	case errors.As(err, &status):
		if status.Status == 401 || status.Status == 403 || status.Status == 429 {
			return ""
		}
		return fmt.Sprintf("http_%d", status.Status)
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &network) && network.Timeout():
		return "timeout"
	case errors.Is(err, httpclient.ErrResponseTooLarge):
		return "too_large"
	case network != nil, errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF), errors.Is(err, io.ErrClosedPipe):
		return "connection"
	case errors.Is(err, errInvalid), errors.Is(err, gzip.ErrHeader), errors.Is(err, gzip.ErrChecksum), errors.As(err, &corrupt):
		return "invalid_page"
	}
	return ""
}

func sfListReader(read request) request {
	return func(raw string, body []byte) ([]byte, error) {
		data, err := read(raw, body)
		switch SFPageIssue(err) {
		case "connection", "timeout":
			return read(raw, body)
		}
		return data, err
	}
}
