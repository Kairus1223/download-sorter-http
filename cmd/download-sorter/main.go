package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var categories = map[string][]string{
	"Images":    {".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".svg", ".tif", ".tiff", ".heic"},
	"Documents": {".pdf", ".doc", ".docx", ".odt", ".rtf", ".txt", ".md", ".xls", ".xlsx", ".ods", ".ppt", ".pptx", ".csv"},
	"Videos":    {".mp4", ".mkv", ".mov", ".avi", ".wmv", ".webm", ".m4v", ".mpeg", ".mpg"},
	"Archives":  {".zip", ".rar", ".7z", ".tar", ".gz", ".bz2", ".xz", ".tgz"},
}

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("cannot determine home directory: %v", err)
	}

	defaultDir := filepath.Join(home, "Downloads")
	dir := flag.String("dir", defaultDir, "directory to organize (default: ~/Downloads)")
	dryRun := flag.Bool("dry-run", false, "show planned moves without changing files")
	daemon := flag.Bool("daemon", false, "run continuously with the HTTP status endpoint")
	interval := flag.Duration("interval", 5*time.Minute, "delay between daemon scans")
	httpAddr := flag.String("http-addr", "127.0.0.1:8080", "HTTP status address in daemon mode")
	flag.Parse()

	if *daemon {
		if err := runDaemon(*dir, *dryRun, *interval, *httpAddr); err != nil {
			log.Fatal(err)
		}
		return
	}

	if _, err := organize(*dir, *dryRun); err != nil {
		log.Fatal(err)
	}
}

type runStats struct {
	ScannedEntries  int
	RecognizedFiles int
	Processed       int
	Planned         int
	Skipped         int
	Errors          int
	ByCategory      map[string]int
}

func newRunStats() runStats {
	byCategory := make(map[string]int, len(categories))
	for category := range categories {
		byCategory[category] = 0
	}
	return runStats{ByCategory: byCategory}
}

func organize(dir string, dryRun bool) (runStats, error) {
	result := newRunStats()
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return result, fmt.Errorf("resolve directory: %w", err)
	}

	info, err := os.Stat(absDir)
	if err != nil {
		return result, fmt.Errorf("open downloads directory: %w", err)
	}
	if !info.IsDir() {
		return result, fmt.Errorf("%q is not a directory", absDir)
	}

	entries, err := os.ReadDir(absDir)
	if err != nil {
		return result, fmt.Errorf("read downloads directory: %w", err)
	}

	mode := "MOVE"
	if dryRun {
		mode = "DRY-RUN"
	}
	fmt.Printf("Download Sorter [%s]\nDirectory: %s\n", mode, absDir)

	for _, entry := range entries {
		result.ScannedEntries++

		// Only process regular files. Directories and symlinks are left untouched.
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			result.Skipped++
			continue
		}

		category := categoryFor(entry.Name())
		if category == "" {
			result.Skipped++
			continue
		}
		result.RecognizedFiles++

		source := filepath.Join(absDir, entry.Name())
		targetDir := filepath.Join(absDir, category)
		if !dryRun {
			if err := os.MkdirAll(targetDir, 0o755); err != nil {
				result.Errors++
				fmt.Fprintf(os.Stderr, "ERROR: cannot create destination directory for %q: %v\n", entry.Name(), err)
				continue
			}
		}
		target, err := uniqueDestination(targetDir, entry.Name())
		if err != nil {
			result.Errors++
			fmt.Fprintf(os.Stderr, "ERROR: cannot choose destination for %q: %v\n", entry.Name(), err)
			continue
		}

		if dryRun {
			fmt.Printf("[planned] %s -> %s\n", source, target)
			result.Planned++
			continue
		}

		if err := moveFile(source, target); err != nil {
			result.Errors++
			fmt.Fprintf(os.Stderr, "ERROR: cannot move %q: %v\n", entry.Name(), err)
			continue
		}
		fmt.Printf("[moved] %s -> %s\n", entry.Name(), filepath.Base(target))
		result.Processed++
		result.ByCategory[category]++
	}

	action := "moved"
	count := result.Processed
	if dryRun {
		action = "planned"
		count = result.Planned
	}
	fmt.Println("---- Summary ----")
	fmt.Printf("Scanned entries: %d\n", result.ScannedEntries)
	fmt.Printf("Recognized files: %d\n", result.RecognizedFiles)
	fmt.Printf("Files %s: %d\n", action, count)
	fmt.Printf("Skipped entries: %d\n", result.Skipped)
	fmt.Printf("Errors: %d\n", result.Errors)
	return result, nil
}

func categoryFor(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	for category, extensions := range categories {
		for _, candidate := range extensions {
			if ext == candidate {
				return category
			}
		}
	}
	return ""
}

// uniqueDestination never overwrites an existing file. Duplicate names receive
// a numeric suffix, e.g. report (1).pdf.
func uniqueDestination(dir, name string) (string, error) {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	candidate := filepath.Join(dir, name)
	for n := 1; ; n++ {
		_, err := os.Lstat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			return candidate, nil
		}
		if err != nil {
			return "", err
		}
		candidate = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, n, ext))
	}
}

// moveFile first tries a rename. If source and destination are on different
// filesystems, it copies to a temporary file and then removes the source.
func moveFile(source, destination string) error {
	if err := os.Rename(source, destination); err == nil {
		return nil
	}

	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp, err := os.CreateTemp(filepath.Dir(destination), ".download-sorter-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, destination); err != nil {
		return err
	}
	if err := os.Remove(source); err != nil {
		return fmt.Errorf("copied file but could not remove source: %w", err)
	}
	return nil
}
