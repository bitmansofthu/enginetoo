package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Cd1s/EngineX-OS/pkg/rbconvert"
)

func main() {
	var (
		drive    = flag.String("drive", "", "Path to mounted USB/SD drive containing PIONEER/rekordbox export (required)")
		forcePDB = flag.Bool("pdb", false, "Force using Device Library export.pdb instead of OneLibrary exportLibrary.db")
		keepTemp = flag.Bool("keep-temp", false, "Keep temporary build directory for debugging")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "enginetoo converts a Rekordbox USB export to an Engine DJ library.\n\n")
		fmt.Fprintf(os.Stderr, "It reads the Rekordbox export (OneLibrary exportLibrary.db by default, or export.pdb),\n")
		fmt.Fprintf(os.Stderr, "builds a fresh Engine Library in a temporary directory, then replaces only\n")
		fmt.Fprintf(os.Stderr, "Engine Library/Database2 and Engine Library/Artwork on the drive.\n")
		fmt.Fprintf(os.Stderr, "PIONEER/rekordbox files are never modified, so Rekordbox and Engine can coexist.\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n  enginex-rbconvert --drive <path> [--pdb] [--keep-temp]\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *drive == "" {
		flag.Usage()
		os.Exit(2)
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
