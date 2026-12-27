package rbconvert

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Cd1s/EngineX-OS/pkg/compat"
	_ "modernc.org/sqlite"
)

// Progress is a coarse update while Convert runs (0..100).
type Progress struct {
	Stage   string `json:"stage"`
	Percent int    `json:"percent"`
}

type Options struct {
	Drive    string
	ForcePDB bool
	KeepTemp bool
	// Source selects a specific database on Drive (OneLibrary or Device Library).
	// When empty, OneLibrary is preferred over Device Library, as with --pdb for CLI.
	Source   SourceKind
	Progress func(Progress)
}

func report(o Options, stage string, percent int) {
	if o.Progress != nil {
		o.Progress(Progress{Stage: stage, Percent: percent})
	}
}

type Result struct {
	Source      string
	Tracks      int
	Playlists   int
	Degraded    int
	Artwork     int
	Overviews   int
	TempDir     string
	PublishedDB string
}

func Convert(ctx context.Context, opt Options) (Result, error) {
	var res Result
	if opt.Drive == "" {
		return res, errors.New("--drive is required")
	}
	mount, err := filepath.Abs(opt.Drive)
	if err != nil {
		return res, err
	}
	mount = filepath.Clean(mount)
	r, err := compat.NewResolver(mount)
	if err != nil {
		return res, fmt.Errorf("drive: %w", err)
	}

	report(opt, "Reading Rekordbox export", 2)
	libs, sourceName, err := selectAndRead(ctx, r, mount, opt)
	if err != nil {
		return res, err
	}
	res.Source = sourceName
	log.Printf("source: %s", sourceName)

	report(opt, "Preparing tracks", 6)
	view, err := buildView(libs)
	if err != nil {
		return res, err
	}
	resolveTrackPaths(r, view)
	res.Tracks = len(view.Tracks)
	res.Playlists = len(view.Playlists)
	log.Printf("tracks: %d, playlists: %d", len(view.Tracks), len(view.Playlists))

	tmpRoot, err := os.MkdirTemp("", "enginetoo-*")
	if err != nil {
		return res, err
	}
	res.TempDir = tmpRoot
	cleanupTemp := !opt.KeepTemp
	defer func() {
		if cleanupTemp {
			_ = os.RemoveAll(tmpRoot)
		}
	}()

	dbDir := filepath.Join(tmpRoot, "Engine Library", "Database2")
	artDir := filepath.Join(tmpRoot, "Engine Library", "Artwork")
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		return res, err
	}
	if err := os.MkdirAll(artDir, 0o755); err != nil {
		return res, err
	}

	report(opt, "Creating Engine database", 10)
	ids, libraryUUID, err := buildBase(ctx, tmpRoot, view)
	if err != nil {
		return res, err
	}
	log.Printf("library: uuid=%s tracks inserted=%d", libraryUUID, len(ids))

	report(opt, "Processing tracks", 15)
	degraded, artN, ovN, err := applyPerformance(ctx, r, mount, tmpRoot, dbDir, artDir, libraryUUID, view, ids,
		func(done, total int) {
			if total > 0 {
				report(opt, fmt.Sprintf("Processing tracks (%d/%d)", done, total), 15+int(80*float64(done)/float64(total)))
			}
		})
	if err != nil {
		return res, err
	}
	res.Degraded, res.Artwork, res.Overviews = degraded, artN, ovN

	report(opt, "Checking database", 97)
	if err := integrityCheck(ctx, filepath.Join(dbDir, "m.db")); err != nil {
		return res, err
	}
	if err := ensureNoPioneerChanges(mount); err != nil {
		// just a sanity warning in code path; actual check is by not writing there
		log.Printf("warning: %v", err)
	}

	if err := ctx.Err(); err != nil {
		return res, err
	}
	report(opt, "Publishing to drive", 99)
	if err := publish(tmpRoot, mount); err != nil {
		return res, err
	}
	res.PublishedDB = filepath.Join(mount, "Engine Library", "Database2", "m.db")
	cleanupTemp = !opt.KeepTemp
	report(opt, "Done", 100)
	return res, nil
}
