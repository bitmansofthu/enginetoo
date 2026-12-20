package enginedb

import (
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
)

// fileDSN builds a modernc.org/sqlite file: DSN. It handles Windows drive letters.
func fileDSN(path string, rawQuery string) string {
	p := filepath.ToSlash(path)
	if runtime.GOOS == "windows" {
		// file:C:/path?query or file:///C:/path?query
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		u := url.URL{Scheme: "file", Path: p, RawQuery: rawQuery}
		return u.String()
	}
	u := url.URL{Scheme: "file", Path: p, RawQuery: rawQuery}
	return u.String()
}
