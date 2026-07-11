package launcher

import (
	"bytes"
	"io"
	"strings"
	"time"
)

func timeNow() time.Time { return time.Now() }

func expiryDur(seconds int64) time.Duration {
	if seconds <= 0 {
		seconds = 3600
	}
	return time.Duration(seconds) * time.Second
}

func bytesReader(b []byte) io.Reader { return bytes.NewReader(b) }

// splitArgs splits a launch-arguments string into tokens. Quoted segments are
// kept intact (best-effort, no nested quotes).
func splitArgs(s string) []string {
	var out []string
	for _, f := range strings.Fields(s) {
		out = append(out, unquote(f))
	}
	return out
}

func unquote(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}
