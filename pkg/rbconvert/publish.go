package rbconvert

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func publish(tmpRoot, mount string) error {
	engineLib := filepath.Join(mount, "Engine Library")
	if err := os.MkdirAll(engineLib, 0o755); err != nil {
		return fmt.Errorf("create Engine Library: %w", err)
	}
	stage := filepath.Join(engineLib, ".enginex-rbconvert-stage")
	_ = os.RemoveAll(stage)
	if err := os.MkdirAll(stage, 0o755); err != nil {
		return fmt.Errorf("create staging dir: %w", err)
	}
	defer os.RemoveAll(stage)

	srcDB := filepath.Join(tmpRoot, "Engine Library", "Database2")
	srcArt := filepath.Join(tmpRoot, "Engine Library", "Artwork")
	dstDBStage := filepath.Join(stage, "Database2")
	dstArtStage := filepath.Join(stage, "Artwork")

	if err := copyDir(srcDB, dstDBStage); err != nil {
		return fmt.Errorf("stage Database2: %w", err)
	}
	if err := copyDir(srcArt, dstArtStage); err != nil {
		return fmt.Errorf("stage Artwork: %w", err)
	}

	// Replace targets. Remove old then move staged in.
	oldDB := filepath.Join(engineLib, "Database2")
	oldArt := filepath.Join(engineLib, "Artwork")
	if err := os.RemoveAll(oldDB); err != nil {
		return fmt.Errorf("remove old Database2: %w", err)
	}
	if err := os.Rename(dstDBStage, oldDB); err != nil {
		// rename may fail across devices? stage is on same drive, so should work.
		// fallback: copy
		if err2 := copyDir(dstDBStage, oldDB); err2 != nil {
			return fmt.Errorf("install Database2: rename: %v; copy: %w", err, err2)
		}
	}
	if err := os.RemoveAll(oldArt); err != nil {
		return fmt.Errorf("remove old Artwork: %w", err)
	}
	if err := os.Rename(dstArtStage, oldArt); err != nil {
		if err2 := copyDir(dstArtStage, oldArt); err2 != nil {
			return fmt.Errorf("install Artwork: rename: %v; copy: %w", err, err2)
		}
	}
	// best-effort sync of directory
	syncDir(engineLib)
	return nil
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		return copyFile(p, target, info.Mode())
	})
}

func copyFile(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func syncDir(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	_ = f.Sync()
	_ = f.Close()
}
