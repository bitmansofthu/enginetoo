package rbconvert

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/Cd1s/EngineX-OS/pkg/compat"
	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

type sourceKind string

const (
	kindPDB        sourceKind = "pdb"
	kindOneLibrary sourceKind = "onelibrary"
)

type sourceFile struct {
	kind sourceKind
	rel  string
	path string
}

func selectAndRead(ctx context.Context, r *compat.Resolver, mount string, opt Options) ([]*rekordbox.Library, string, error) {
	pdb, pdbErr := findFile(r, []string{"PIONEER/rekordbox/export.pdb"})
	one, oneErr := findFile(r, []string{"PIONEER/rekordbox/exportLibrary.db", "PIONEER/rekordbox/exportOneLibrary.db"})
	if pdbErr != nil {
		return nil, "", pdbErr
	}
	if oneErr != nil {
		return nil, "", oneErr
	}

	var selected []sourceFile
	switch {
	case opt.Source == SourceDeviceLibrary:
		if pdb == nil {
			return nil, "", fmt.Errorf("Device Library (export.pdb) was not found on %s", mount)
		}
		selected = []sourceFile{{kind: kindPDB, rel: pdb.rel, path: pdb.path}}
	case opt.Source == SourceOneLibrary:
		if one == nil {
			return nil, "", fmt.Errorf("OneLibrary (exportLibrary.db) was not found on %s", mount)
		}
		selected = []sourceFile{{kind: kindOneLibrary, rel: one.rel, path: one.path}}
	case opt.Source != "":
		return nil, "", fmt.Errorf("unknown source kind %q", opt.Source)
	case opt.ForcePDB:
		if pdb == nil {
			return nil, "", fmt.Errorf("--pdb was specified but export.pdb was not found on %s", mount)
		}
		selected = []sourceFile{{kind: kindPDB, rel: pdb.rel, path: pdb.path}}
	case one != nil && pdb != nil:
		log.Printf("both exportLibrary.db and export.pdb found; using OneLibrary (%s). Pass --pdb to force Device Library (export.pdb).", one.rel)
		selected = []sourceFile{{kind: kindOneLibrary, rel: one.rel, path: one.path}}
	case one != nil:
		selected = []sourceFile{{kind: kindOneLibrary, rel: one.rel, path: one.path}}
	case pdb != nil:
		log.Printf("using Device Library (%s)", pdb.rel)
		selected = []sourceFile{{kind: kindPDB, rel: pdb.rel, path: pdb.path}}
	default:
		return nil, "", fmt.Errorf("no rekordbox export found (expected PIONEER/rekordbox/exportLibrary.db or export.pdb) on %s", mount)
	}

	var libs []*rekordbox.Library
	var names []string
	for _, sf := range selected {
		lib, err := readSource(ctx, sf)
		if err != nil {
			// if merging both and secondary fails, report clearly
			return nil, "", fmt.Errorf("read %s: %w", sf.rel, err)
		}
		libs = append(libs, lib)
		names = append(names, sf.rel)
	}
	return libs, strings.Join(names, " + "), nil
}

type foundFile struct{ rel, path string }

func findFile(r *compat.Resolver, candidates []string) (*foundFile, error) {
	for _, c := range candidates {
		rel, err := r.Resolve(c)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		full := r.FullPath(rel)
		st, err := os.Stat(full)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, err
		}
		if !st.Mode().IsRegular() {
			continue
		}
		return &foundFile{rel: rel, path: full}, nil
	}
	return nil, nil
}

func readSource(ctx context.Context, sf sourceFile) (*rekordbox.Library, error) {
	switch sf.kind {
	case kindPDB:
		return rekordbox.ReadPDB(sf.path)
	case kindOneLibrary:
		return rekordbox.ReadSQLite(ctx, sf.path, nil)
	default:
		return nil, fmt.Errorf("unknown source kind %q", sf.kind)
	}
}

func ensureNoPioneerChanges(mount string) error { return nil }
