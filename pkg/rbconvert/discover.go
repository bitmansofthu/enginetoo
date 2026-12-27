package rbconvert

import (
	"os"
	"path/filepath"

	"github.com/Cd1s/EngineX-OS/pkg/compat"
)

// SourceKind identifies one of the Rekordbox export formats a drive can hold.
type SourceKind string

const (
	SourceOneLibrary    SourceKind = "onelibrary"
	SourceDeviceLibrary SourceKind = "pdb"
)

// Source is a convertible Rekordbox database found on a drive.
type Source struct {
	Kind  SourceKind `json:"kind"`
	Label string     `json:"label"` // "OneLibrary" or "Device Library"
	Path  string     `json:"path"`
	Rel   string     `json:"rel"`
}

// Drive is a mounted volume that holds at least one Rekordbox export.
type Drive struct {
	Label   string   `json:"label"` // "E:" on Windows, volume name elsewhere
	Path    string   `json:"path"`
	Sources []Source `json:"sources"`
}

// OptionLabel is how the drive and database type appear in a selector.
func (d Drive) OptionLabel(s Source) string {
	return d.Label + " - " + s.Label
}

// DetectSources reports the Rekordbox databases on mount, in selector order:
// OneLibrary first, then Device Library. Both can be present on the same stick.
func DetectSources(mount string) []Source {
	r, err := compat.NewResolver(mount)
	if err != nil {
		return nil
	}
	var out []Source
	if one, err := findFile(r, []string{"PIONEER/rekordbox/exportLibrary.db", "PIONEER/rekordbox/exportOneLibrary.db"}); err == nil && one != nil {
		out = append(out, Source{Kind: SourceOneLibrary, Label: "OneLibrary", Path: one.path, Rel: one.rel})
	}
	if pdb, err := findFile(r, []string{"PIONEER/rekordbox/export.pdb"}); err == nil && pdb != nil {
		out = append(out, Source{Kind: SourceDeviceLibrary, Label: "Device Library", Path: pdb.path, Rel: pdb.rel})
	}
	return out
}

// candidateRoots is a variable so tests can point discovery at a fixture directory.
var candidateRoots = driveCandidates

// DiscoverDrives scans mounted volumes and returns those with a Rekordbox export.
// Each database on a volume becomes its own Source, so a stick with both exports
// yields two entries ("E: - OneLibrary" and "E: - Device Library").
func DiscoverDrives() []Drive {
	seen := map[string]bool{}
	out := []Drive{}
	for _, root := range candidateRoots() {
		root = filepath.Clean(root)
		if seen[root] {
			continue
		}
		seen[root] = true
		st, err := os.Stat(root)
		if err != nil || !st.IsDir() {
			continue
		}
		sources := DetectSources(root)
		if len(sources) == 0 {
			continue
		}
		out = append(out, Drive{
			Label:   driveLabel(root),
			Path:    root,
			Sources: sources,
		})
	}
	return out
}
