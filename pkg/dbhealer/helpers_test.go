package dbhealer

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// Standalone-extract test helpers, kept here because their upstream homes
// (own_analysis_test.go, reserve_bridge_test.go) belong to deck-only packages.

// quickCuesBlobs is quickCues with eight pads, the first at pos (-1: unset), and the main cue.
func quickCuesBlobs(pos float64, moved bool) []byte {
	raw := []byte{0, 0, 0, 0, 0, 0, 0, 8}
	for i := 0; i < 8; i++ {
		b := make([]byte, 13)
		putBEFloat(b[1:9], map[bool]float64{true: pos, false: -1}[i == 0])
		raw = append(raw, b...)
	}
	tail := make([]byte, 17)
	putBEFloat(tail[:8], 1000)
	putBEFloat(tail[9:], 1000)
	if moved {
		tail[8] = 1
	}
	return EncodeQCompress(append(raw, tail...))
}

// lockedBuffer collects a child's output; the test may read it while the child still writes.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// reserve12Volume is a volume whose library is reserve12Library's: mount/Engine Library/Database2/m.db.
func reserve12Volume(t *testing.T, mount string, seed string) (live string) {
	t.Helper()
	dir := filepath.Join(mount, "Engine Library", "Database2")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(seed)
	if err != nil {
		t.Fatal(err)
	}
	live = filepath.Join(dir, "m.db")
	if err = os.WriteFile(live, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return live
}
