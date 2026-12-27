package rbconvert

import (
	"context"
	"crypto/sha1"
	"database/sql"
	"encoding/base64"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/Cd1s/EngineX-OS/pkg/compat"
	"github.com/Cd1s/EngineX-OS/pkg/enginedb"
	"github.com/Cd1s/EngineX-OS/pkg/rbstate"
	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
	_ "modernc.org/sqlite"
)

func buildBase(ctx context.Context, tmpRoot string, v *view) ([]int64, string, error) {
	dbDir := filepath.Join(tmpRoot, "Engine Library", "Database2")
	rows := make([]enginedb.TrackRow, len(v.Tracks))
	for i, t := range v.Tracks {
		rows[i] = enginedb.TrackRow{Rel: t.Rel, Track: t.Track}
	}
	playlists := sortPlaylists(v.Playlists)
	// We'll need ids inside callback; BuildLibrary gives them after insert.
	// We'll build lists in callback using ids.
	var capturedIDs []int64
	ids, uuid, _, err := enginedb.BuildLibrary(ctx, dbDir, "", rows, func(b *enginedb.Batch, ids []int64) error {
		capturedIDs = append(capturedIDs[:0], ids...)
		return writePlaylists(ctx, b, v, ids, playlists)
	})
	if err != nil {
		return nil, "", err
	}
	_ = capturedIDs
	return ids, uuid, nil
}

func writePlaylists(ctx context.Context, b *enginedb.Batch, v *view, ids []int64, playlists []rekordbox.Playlist) error {
	if len(playlists) == 0 {
		return nil
	}
	mapIDs := v.playlistEngineIDs(ids)
	// create playlists in parent order; need mapping from source playlist id to engine playlist id
	engID := map[uint32]int64{}
	// ensure parents come before children
	ordered := orderPlaylists(playlists)
	for _, p := range ordered {
		parent := int64(0)
		if p.ParentID != 0 {
			parent = engID[p.ParentID]
		}
		id, err := b.InsertList(ctx, enginedb.ListRow{Title: p.Name, Parent: parent})
		if err != nil {
			// try to find existing
			if id2, err2 := b.FindList(ctx, p.Name, parent); err2 == nil && id2 != 0 {
				id = id2
			} else {
				return fmt.Errorf("playlist %q: %w", p.Name, err)
			}
		}
		engID[p.ID] = id
		if !p.Folder && len(p.Tracks) > 0 {
			tracks := mapIDs(p.Tracks)
			if err := b.SetEntries(ctx, id, tracks); err != nil {
				return fmt.Errorf("playlist %q entries: %w", p.Name, err)
			}
		}
	}
	_ = ctx
	return nil
}

func orderPlaylists(pl []rekordbox.Playlist) []rekordbox.Playlist {
	out := append([]rekordbox.Playlist(nil), pl...)
	// stable topological-ish sort by parent depth
	byID := map[uint32]rekordbox.Playlist{}
	for _, p := range out {
		byID[p.ID] = p
	}
	depth := func(id uint32) int {
		d := 0
		for i := 0; i < 100; i++ {
			p, ok := byID[id]
			if !ok || p.ParentID == 0 {
				return d
			}
			d++
			id = p.ParentID
		}
		return d
	}
	sortSliceStable(out, func(a, b rekordbox.Playlist) bool {
		da, db := depth(a.ID), depth(b.ID)
		if da != db {
			return da < db
		}
		if a.ParentID != b.ParentID {
			return a.ParentID < b.ParentID
		}
		if a.SortOrder != b.SortOrder {
			return a.SortOrder < b.SortOrder
		}
		return a.ID < b.ID
	})
	return out
}

func sortSliceStable[T any](s []T, less func(a, b T) bool) {
	// simple insertion sort stable for small N; playlists usually small
	for i := 1; i < len(s); i++ {
		j := i
		for j > 0 && less(s[j], s[j-1]) {
			s[j], s[j-1] = s[j-1], s[j]
			j--
		}
	}
}

func applyPerformance(ctx context.Context, r *compat.Resolver, mount, tmpRoot, dbDir, artDir, libraryUUID string, v *view, ids []int64, progress func(done, total int)) (degraded, artN, ovN int, err error) {
	dbPath := filepath.Join(dbDir, "m.db")
	db, err := sql.Open("sqlite", dsn(dbPath, "_pragma=busy_timeout(5000)&_pragma=journal_mode(DELETE)&_pragma=synchronous(FULL)"))
	if err != nil {
		return 0, 0, 0, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, 0, err
	}
	defer tx.Rollback()

	coverCache := map[[sha1.Size]byte]int64{}
	for i, te := range v.Tracks {
		if i >= len(ids) {
			break
		}
		id := ids[i]
		if err := ctx.Err(); err != nil {
			return degraded, artN, ovN, err
		}
		if i%250 == 0 {
			log.Printf("processing %d/%d", i, len(v.Tracks))
		}
		if progress != nil {
			progress(i, len(v.Tracks))
		}
		src, err := enginedb.StatTrack(ctx, r, te.Track)
		built := (*rbstate.Staged)(nil)
		perf := enginedb.Performance{}
		if err != nil {
			degraded++
			log.Printf("warn: track %s: %v", debugTrack(te), err)
		} else {
			built, err = enginedb.BuildTrack(r, te.Track, src, enginedb.ReadOptions{})
			if err != nil {
				degraded++
				log.Printf("warn: build %s: %v", debugTrack(te), err)
				built = nil
			}
		}
		if built != nil {
			perf = enginedb.Performance{TrackData: built.Perf.TrackData, Overview: built.Perf.Overview, Beats: built.Perf.Beats, QuickCues: built.Perf.QuickCues, Loops: built.Perf.Loops, ActiveLoops: built.Perf.ActiveLoops, Complete: built.Perf.Complete}
			if err := writePerformance(tx, id, te.Track, built, perf); err != nil {
				return degraded, artN, ovN, fmt.Errorf("write perf %s: %w", debugTrack(te), err)
			}
			if len(built.RGB) > 0 {
				if err := enginedb.WriteRGBOverviewAtomic(dbDir, libraryUUID, id, built.RGB); err == nil {
					ovN++
				} else {
					log.Printf("warn: rgb %s: %v", debugTrack(te), err)
				}
			}
			if len(built.Art) > 0 {
				if err := putArtworkTx(tx, artDir, coverCache, id, built.Art); err != nil {
					log.Printf("warn: artwork %s: %v", debugTrack(te), err)
				} else {
					artN++
				}
			}
		}
		// update basic facts if built has them
		if built != nil && (built.Facts.Duration > 0 || built.Facts.FileBytes > 0 || built.Facts.Bitrate > 0) {
			_, _ = tx.Exec(`UPDATE Track SET length=CASE WHEN ?1>0 THEN ?1 ELSE length END, bitrate=CASE WHEN ?2>0 THEN ?2 ELSE bitrate END, fileBytes=CASE WHEN ?3>0 THEN ?3 ELSE fileBytes END WHERE id=?4`,
				int(built.Facts.Duration+0.5), built.Facts.Bitrate, built.Facts.FileBytes, id)
		}
		// commit periodically
		if i > 0 && i%500 == 0 {
			if err := tx.Commit(); err != nil {
				return degraded, artN, ovN, err
			}
			tx, err = db.BeginTx(ctx, nil)
			if err != nil {
				return degraded, artN, ovN, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return degraded, artN, ovN, err
	}
	return degraded, artN, ovN, nil
}

func dsn(path string, rawQuery string) string {
	p := filepath.ToSlash(path)
	if len(p) >= 2 && p[1] == ':' {
		p = "/" + p
	}
	u := url.URL{Scheme: "file", Path: p, RawQuery: rawQuery}
	return u.String()
}

func writePerformance(tx *sql.Tx, id int64, t rekordbox.Track, built *rbstate.Staged, p enginedb.Performance) error {
	bpm := built.Facts.BPM
	if bpm == 0 {
		bpm = t.BPM
	}
	if bpm >= 499.5 {
		bpm = 0
	}
	_, err := tx.Exec(`UPDATE PerformanceData SET trackData=?,overviewWaveFormData=?,beatData=?,quickCues=?,loops=?,thirdPartySourceId=NULL,activeOnLoadLoops=? WHERE trackId=?`,
		p.TrackData, p.Overview, p.Beats, p.QuickCues, p.Loops, p.ActiveLoops, id)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`UPDATE Track SET isAnalyzed=?, bpm=CASE WHEN ?2>0 THEN ?2 ELSE bpm END, bpmAnalyzed=CASE WHEN ?3>0 THEN ?3 ELSE bpmAnalyzed END WHERE id=?4`,
		boolToInt(p.Complete), int(bpm+0.5), bpm, id)
	return err
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func putArtworkTx(tx *sql.Tx, artDir string, cache map[[sha1.Size]byte]int64, trackID int64, image []byte) error {
	if len(image) == 0 {
		return nil
	}
	h := sha1.Sum(image)
	sum := h[:]
	artID, ok := cache[h]
	if !ok {
		// write file
		name := base64.RawURLEncoding.EncodeToString(sum) + ".jpg"
		if err := os.MkdirAll(artDir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(artDir, name), image, 0o644); err != nil {
			return err
		}
		// insert or find
		err := tx.QueryRow(`SELECT id FROM AlbumArt WHERE hash=? LIMIT 1`, sum).Scan(&artID)
		if err == sql.ErrNoRows {
			res, err2 := tx.Exec(`INSERT INTO AlbumArt(hash,albumArt) VALUES(?,?)`, sum, image)
			if err2 != nil {
				return err2
			}
			artID, err = res.LastInsertId()
			if err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		cache[h] = artID
	}
	_, err := tx.Exec(`UPDATE Track SET albumArtId=? WHERE id=?`, artID, trackID)
	return err
}

func integrityCheck(ctx context.Context, dbPath string) error {
	db, err := sql.Open("sqlite", dsn(dbPath, "mode=ro"))
	if err != nil {
		return err
	}
	defer db.Close()
	var res string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&res); err != nil {
		return err
	}
	if strings.TrimSpace(strings.ToLower(res)) != "ok" {
		return fmt.Errorf("integrity_check: %s", res)
	}
	return nil
}
