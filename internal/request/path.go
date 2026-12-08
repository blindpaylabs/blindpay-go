package request

import (
	"fmt"
	"net/url"
)

// Pathf builds a request path from a format with one %s per path segment,
// percent-encoding every argument with url.PathEscape so an ID such as
// "a/b" or "../x" cannot change the route ("a/b" -> "a%2Fb").
func Pathf(format string, segments ...string) string {
	args := make([]any, len(segments))
	for i, s := range segments {
		args[i] = escapeSegment(s)
	}
	return fmt.Sprintf(format, args...)
}

// escapeSegment percent-encodes one path segment. url.PathEscape leaves "."
// and ".." untouched, but those exact segments are dot-segments: clients and
// servers that normalize paths (RFC 3986 section 5.2.4) resolve them against
// the parent path, changing the route. Encode their dots so the segment
// stays a single literal segment.
func escapeSegment(s string) string {
	switch escaped := url.PathEscape(s); escaped {
	case ".":
		return "%2E"
	case "..":
		return "%2E%2E"
	default:
		return escaped
	}
}
