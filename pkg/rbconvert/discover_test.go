package rbconvert

import (
	"os"
	"path/filepath"
	"testing"
)

func fakeStick(t *testing.T, files ...string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "PIONEER", "rekordbox")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("fixture"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestDetectSourcesBothLibraries(t *testing.T) {
	root := fakeStick(t, "export.pdb", "exportLibrary.db", "exportOneLibrary.db")
	got := DetectSources(root)
	if len(got) != 2 {
		t.Fatalf("got %d sources, want 2", len(got))
	}
	if got[0].Kind != SourceOneLibrary || got[0].Label != "OneLibrary" {
		t.Fatalf("first source = %+v, want OneLibrary", got[0])
	}
	if got[1].Kind != SourceDeviceLibrary || got[1].Label != "Device Library" {
		t.Fatalf("second source = %+v, want Device Library", got[1])
	}
}

func TestDetectSourcesOnlyPDB(t *testing.T) {
	root := fakeStick(t, "export.pdb")
	got := DetectSources(root)
	if len(got) != 1 || got[0].Kind != SourceDeviceLibrary {
		t.Fatalf("got %+v, want one Device Library", got)
	}
}

func TestDiscoverDrivesListsEveryLibrary(t *testing.T) {
	root := fakeStick(t, "export.pdb", "exportLibrary.db")
	old := candidateRoots
	candidateRoots = func() []string { return []string{root} }
	t.Cleanup(func() { candidateRoots = old })

	drives := DiscoverDrives()
	if len(drives) != 1 {
		t.Fatalf("got %d drives, want 1", len(drives))
	}
	d := drives[0]
	if len(d.Sources) != 2 {
		t.Fatalf("got %d sources, want 2", len(d.Sources))
	}
	want := []string{d.Label + " - OneLibrary", d.Label + " - Device Library"}
	for i, w := range want {
		if label := d.OptionLabel(d.Sources[i]); label != w {
			t.Fatalf("option %d = %q, want %q", i, label, w)
		}
	}
}

func TestDiscoverDrivesSkipsIncompatibleStick(t *testing.T) {
	root := t.TempDir()
	old := candidateRoots
	candidateRoots = func() []string { return []string{root} }
	t.Cleanup(func() { candidateRoots = old })

	if got := DiscoverDrives(); len(got) != 0 {
		t.Fatalf("got %+v, want no drives", got)
	}
}
