package rbconvert

import (
	"errors"
	"fmt"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/Cd1s/EngineX-OS/pkg/compat"
	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

type trackEntry struct {
	Track rekordbox.Track
	Rel   string // resolved volume-relative path
}

type view struct {
	Tracks    []trackEntry
	Playlists []rekordbox.Playlist
	// by rekordbox source track ID -> index in Tracks
	index map[uint32]int
}

func buildView(libs []*rekordbox.Library) (*view, error) {
	if len(libs) == 0 {
		return nil, errors.New("no library loaded")
	}
	v := &view{index: map[uint32]int{}}
	// merge libraries in order (first wins for duplicate path)
	seenPath := map[string]int{}
	for _, lib := range libs {
		for _, t := range lib.Tracks {
			rel, err := compat.CleanRelative(t.Path)
			if err != nil {
				// keep but mark unresolved; skip empty
				if strings.TrimSpace(t.Path) == "" {
					continue
				}
				rel = strings.TrimLeft(strings.ReplaceAll(t.Path, "\\", "/"), "/")
				rel = path.Clean(rel)
			}
			key := foldPath(rel)
			if prev, ok := seenPath[key]; ok {
				// duplicate path - keep first, but remember source id alias
				v.index[t.ID] = prev
				continue
			}
			idx := len(v.Tracks)
			v.Tracks = append(v.Tracks, trackEntry{Track: t, Rel: rel})
			seenPath[key] = idx
			v.index[t.ID] = idx
		}
		// playlists: take from first library that has them; if multiple, append non-duplicate names?
		// With our selection logic we usually have one lib.
		if len(v.Playlists) == 0 && len(lib.Playlists) > 0 {
			v.Playlists = append(v.Playlists, lib.Playlists...)
		} else if len(lib.Playlists) > 0 {
			// merge extra playlists, avoid id collisions by offsetting IDs
			v.Playlists = mergePlaylists(v.Playlists, lib.Playlists)
		}
	}
	if len(v.Tracks) == 0 {
		return nil, errors.New("no tracks found in rekordbox export")
	}
	return v, nil
}

func foldPath(s string) string {
	// simple casefold-ish key for dedupe; compat resolver handles real filesystem.
	return strings.ToLower(path.Clean(strings.ReplaceAll(s, "\\", "/")))
}

func mergePlaylists(base, extra []rekordbox.Playlist) []rekordbox.Playlist {
	// offset extra IDs to avoid collision
	maxID := uint32(0)
	for _, p := range base {
		if p.ID > maxID {
			maxID = p.ID
		}
	}
	off := maxID + 1000
	for _, p := range extra {
		p.ID += off
		if p.ParentID != 0 {
			p.ParentID += off
		}
		base = append(base, p)
	}
	return base
}

func resolveTrackPaths(r *compat.Resolver, v *view) {
	for i := range v.Tracks {
		rel, err := r.Resolve(v.Tracks[i].Rel)
		if err == nil {
			v.Tracks[i].Rel = rel
			continue
		}
		if errors.Is(err, os.ErrNotExist) {
			// keep cleaned rel; build will mark degraded later when stat fails
			continue
		}
		// other errors (ambiguous etc) - keep cleaned rel
		_ = err
	}
}

func (v *view) playlistEngineIDs(trackIDs []int64) func(src []uint32) []int64 {
	return func(src []uint32) []int64 {
		out := make([]int64, 0, len(src))
		seen := map[int64]bool{}
		for _, id := range src {
			idx, ok := v.index[id]
			if !ok || idx < 0 || idx >= len(trackIDs) {
				continue
			}
			eid := trackIDs[idx]
			if eid <= 0 || seen[eid] {
				continue
			}
			seen[eid] = true
			out = append(out, eid)
		}
		return out
	}
}

func sortPlaylists(pl []rekordbox.Playlist) []rekordbox.Playlist {
	out := append([]rekordbox.Playlist(nil), pl...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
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

func debugTrack(t trackEntry) string {
	return fmt.Sprintf("%s (%s)", t.Track.Title, t.Rel)
}
