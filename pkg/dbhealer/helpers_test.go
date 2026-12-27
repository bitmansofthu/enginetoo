package dbhealer

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Cd1s/EngineX-OS/internal/testlibrary"
)

const s18RaceDetector = false

func mustExec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

func newLibrary(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "m.db")
	schema, err := os.ReadFile("testdata/engine-5.0.4.sql")
	if err != nil {
		t.Fatal(err)
	}
	empty := testlibrary.Prepared(t, "dbhealer", strings.ReplaceAll(string(schema), "CREATE TABLE sqlite_sequence(name,seq);", ""),
		"INSERT INTO Information(uuid,schemaVersionMajor,schemaVersionMinor,schemaVersionPatch) VALUES('test-library',3,0,2)")
	if err := os.WriteFile(path, empty, 0o644); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	mustExec(t, db, "PRAGMA foreign_keys=ON")
	t.Cleanup(func() { db.Close() })
	return db, path
}

func track(t *testing.T, db *sql.DB, id int) {
	t.Helper()
	mustExec(t, db, "INSERT INTO Track(id,path,isAnalyzed) VALUES(?,?,1)", id, fmt.Sprintf("Music/%d.mp3", id))
}

func stockHistoryMount(t *testing.T) (mount, hm string) {
	t.Helper()
	db, path := newLibrary(t)
	track(t, db, 1)
	db.Close()
	mount = t.TempDir()
	dir := filepath.Join(mount, "Engine Library", "Database2")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "m.db"), blob, 0o644); err != nil {
		t.Fatal(err)
	}
	hm = filepath.Join(dir, "hm.db")
	hdb, err := sql.Open("sqlite", hm)
	if err != nil {
		t.Fatal(err)
	}
	hdb.SetMaxOpenConns(1)
	schema, err := os.ReadFile("../../docs/re-report/ENGINE-5.0.4-hm.db-schema.sql")
	if err != nil {
		hdb.Close()
		t.Fatal(err)
	}
	mustExec(t, hdb, strings.ReplaceAll(string(schema), "CREATE TABLE sqlite_sequence(name,seq);", ""))
	mustExec(t, hdb, "INSERT INTO Information(id,uuid,schemaVersionMajor,schemaVersionMinor,schemaVersionPatch) VALUES(1,'hist-s16',3,0,2)")
	mustExec(t, hdb, "PRAGMA foreign_keys=ON")
	if err := hdb.Close(); err != nil {
		t.Fatal(err)
	}
	return mount, hm
}
