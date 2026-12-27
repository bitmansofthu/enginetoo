package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Cd1s/EngineX-OS/internal/gui"
	"github.com/Cd1s/EngineX-OS/pkg/rbconvert"
)

func main() {
	var (
		drive    = flag.String("drive", "", "Path to mounted USB/SD drive containing PIONEER/rekordbox export (CLI mode; omit to open the GUI)")
		guiMode  = flag.String("gui", "auto", "GUI mode when --drive is omitted: auto, native, or browser")
		forcePDB = flag.Bool("pdb", false, "Force using Device Library export.pdb instead of OneLibrary exportLibrary.db")
		keepTemp = flag.Bool("keep-temp", false, "Keep temporary build directory for debugging")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "enginetoo converts a Rekordbox USB export to an Engine DJ library.\n\n")
		fmt.Fprintf(os.Stderr, "Without --drive it opens a native GUI window (or a browser GUI with --gui=browser).\n")
		fmt.Fprintf(os.Stderr, "With --drive it runs headless: it reads the Rekordbox export (OneLibrary\nexportLibrary.db by default, or export.pdb), builds a fresh Engine Library in a\ntemporary directory, then replaces only Engine Library/Database2 and Engine\nLibrary/Artwork on the drive. PIONEER/rekordbox files are never modified, so\nRekordbox and Engine can coexist.\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n  enginetoo [--gui=auto|native|browser] [--pdb] [--keep-temp]\n  enginetoo --drive <path> [--pdb] [--keep-temp]\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *drive == "" {
		var err error
		switch *guiMode {
		case "auto":
			err = gui.Run()
		case "native":
			err = gui.RunNative()
		case "browser":
			err = gui.RunBrowser()
		default:
			err = fmt.Errorf("unknown --gui mode %q (want auto, native, or browser)", *guiMode)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	res, err := rbconvert.Convert(ctx, rbconvert.Options{Drive: *drive, ForcePDB: *forcePDB, KeepTemp: *keepTemp})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("Source:    ", res.Source)
	fmt.Println("Tracks:    ", res.Tracks)
	fmt.Println("Playlists: ", res.Playlists)
	fmt.Println("Degraded:  ", res.Degraded)
	fmt.Println("Artwork:   ", res.Artwork)
	fmt.Println("Overviews: ", res.Overviews)
	fmt.Println("Database:  ", res.PublishedDB)
	if res.TempDir != "" && *keepTemp {
		fmt.Println("Temp dir:  ", res.TempDir)
	}
	fmt.Println("Done. Rekordbox export was left untouched.")
}
