package command

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type ScanOptions struct {
	Recursive bool
	MinSize   int64
	Ext       []string
	Exclude   []string
	JSON      bool
	NoColor   bool
	Paths     []string
}

func Scan(options ScanOptions) error {
	useColor := !options.NoColor
	showUI := true

	if showUI {
		printBanner(useColor)
		printInfo(useColor, "Preparing file list...")
	}

	extFilter := makeExtFilter(options.Ext)
	hashes := make(map[string][]string)
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to resolve working directory: %w", err)
	}

	resolvedPaths := make([]string, 0, len(options.Paths))

	for _, inputPath := range options.Paths {
		resolvedPath, resolveErr := resolveInputPath(inputPath)
		if resolveErr != nil {
			return resolveErr
		}
		resolvedPaths = append(resolvedPaths, resolvedPath)
	}

	totalFiles := 0
	for _, resolvedPath := range resolvedPaths {
		count, countErr := countCandidateFiles(resolvedPath, options, extFilter)
		if countErr != nil {
			return countErr
		}
		totalFiles += count
	}

	if showUI {
		printInfo(useColor, fmt.Sprintf("Files queued for hashing: %d", totalFiles))
	}

	progress := newProgressBar(totalFiles, showUI, useColor)

	for _, resolvedPath := range resolvedPaths {
		if err := collectHashes(resolvedPath, options, extFilter, hashes, true, progress.Increment); err != nil {
			return err
		}
	}
	progress.Finish()

	duplicateGroups := duplicatesOnly(hashes)
	if len(duplicateGroups) == 0 {
		if options.JSON {
			fmt.Println("{}")
			return nil
		}
		printWarning(useColor, "No duplicate groups found.")
		return nil
	}

	keys := make([]string, 0, len(duplicateGroups))
	for hash := range duplicateGroups {
		keys = append(keys, hash)
	}
	sort.Strings(keys)

	formatted := make(map[string][]string, len(duplicateGroups))
	for _, hash := range keys {
		files := duplicateGroups[hash]
		sort.Strings(files)

		relFiles := make([]string, 0, len(files))
		for _, file := range files {
			relFiles = append(relFiles, toRelativeSlashPath(file, cwd))
		}
		sort.Strings(relFiles)
		formatted[hash] = relFiles
	}

	if options.JSON {
		payload, err := json.MarshalIndent(formatted, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to render json output: %w", err)
		}
		fmt.Println(string(payload))
	} else {
		printSectionTitle(useColor, "DUPLICATE GROUPS")
		for i, hash := range keys {
			fmt.Printf("%s\n", paint(useColor, ansiBold+ansiBlue, fmt.Sprintf("Group %d", i+1)))
			for _, name := range formatted[hash] {
				fmt.Printf("  - %s\n", name)
			}
			fmt.Printf("  hash: %s\n", paint(useColor, ansiCyan, hash))
			fmt.Println()
		}
	}

	deleteFiles, err := askDeleteConfirmation()
	if err != nil {
		return err
	}

	if !deleteFiles {
		printInfo(useColor, "No files deleted. Exiting.")
		return nil
	}

	deleted, failed := deleteDuplicateFiles(duplicateGroups, cwd)
	printSuccess(useColor, fmt.Sprintf("Deleted %d duplicate file(s).", len(deleted)))
	for _, path := range deleted {
		fmt.Printf("  - %s\n", toRelativeSlashPath(path, cwd))
	}

	if len(failed) > 0 {
		printError(useColor, fmt.Sprintf("Failed to delete %d file(s):", len(failed)))
		for path, err := range failed {
			fmt.Printf("  - %s: %v\n", toRelativeSlashPath(path, cwd), err)
		}
		return fmt.Errorf("some duplicate files could not be deleted")
	}

	return nil
}

func collectHashes(root string, options ScanOptions, extFilter map[string]struct{}, hashes map[string][]string, showWarnings bool, onHashed func()) error {
	info, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("failed to access %q: %w", root, err)
	}

	if !info.IsDir() {
		if shouldSkipFile(root, info, options, extFilter) {
			return nil
		}
		hash, err := hashFile(root)
		if err != nil {
			if isSkippableAccessError(err) {
				warnSkipped(root, err, showWarnings)
				return nil
			}
			return err
		}
		hashes[hash] = append(hashes[hash], root)
		if onHashed != nil {
			onHashed()
		}
		return nil
	}

	return filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			if isSkippableAccessError(walkErr) {
				warnSkipped(path, walkErr, showWarnings)
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			return walkErr
		}

		if path == root {
			return nil
		}

		if shouldExclude(path, options.Exclude) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			if !options.Recursive {
				return filepath.SkipDir
			}
			return nil
		}

		fileInfo, err := d.Info()
		if err != nil {
			if isSkippableAccessError(err) {
				warnSkipped(path, err, showWarnings)
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			return err
		}

		if shouldSkipFile(path, fileInfo, options, extFilter) {
			return nil
		}

		hash, err := hashFile(path)
		if err != nil {
			if isSkippableAccessError(err) {
				warnSkipped(path, err, showWarnings)
				return nil
			}
			return err
		}
		hashes[hash] = append(hashes[hash], path)
		if onHashed != nil {
			onHashed()
		}
		return nil
	})
}

func countCandidateFiles(root string, options ScanOptions, extFilter map[string]struct{}) (int, error) {
	count := 0

	info, err := os.Stat(root)
	if err != nil {
		return 0, fmt.Errorf("failed to access %q: %w", root, err)
	}

	if !info.IsDir() {
		if shouldSkipFile(root, info, options, extFilter) {
			return 0, nil
		}
		return 1, nil
	}

	err = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			if isSkippableAccessError(walkErr) {
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			return walkErr
		}

		if path == root {
			return nil
		}

		if shouldExclude(path, options.Exclude) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			if !options.Recursive {
				return filepath.SkipDir
			}
			return nil
		}

		fileInfo, infoErr := d.Info()
		if infoErr != nil {
			if isSkippableAccessError(infoErr) {
				return nil
			}
			return infoErr
		}

		if shouldSkipFile(path, fileInfo, options, extFilter) {
			return nil
		}

		count++
		return nil
	})
	if err != nil {
		return 0, err
	}

	return count, nil
}

func shouldSkipFile(path string, info os.FileInfo, options ScanOptions, extFilter map[string]struct{}) bool {
	if info.IsDir() {
		return true
	}

	if options.MinSize > 0 && info.Size() < options.MinSize {
		return true
	}

	if len(extFilter) > 0 {
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
		if _, ok := extFilter[ext]; !ok {
			return true
		}
	}

	return shouldExclude(path, options.Exclude)
}

func shouldExclude(path string, exclude []string) bool {
	normalizedPath := filepath.Clean(path)
	for _, raw := range exclude {
		ex := filepath.Clean(raw)
		if normalizedPath == ex {
			return true
		}
		if strings.HasPrefix(normalizedPath, ex+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("failed to open file %q: %w", path, err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("failed to hash file %q: %w", path, err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

func makeExtFilter(ext []string) map[string]struct{} {
	if len(ext) == 0 {
		return nil
	}

	filter := make(map[string]struct{}, len(ext))
	for _, e := range ext {
		normalized := strings.TrimSpace(strings.TrimPrefix(strings.ToLower(e), "."))
		if normalized != "" {
			filter[normalized] = struct{}{}
		}
	}

	return filter
}

func duplicatesOnly(groups map[string][]string) map[string][]string {
	out := make(map[string][]string)
	for hash, files := range groups {
		if len(files) >= 2 {
			out[hash] = files
		}
	}
	return out
}

func toRelativeSlashPath(path string, cwd string) string {
	clean := filepath.Clean(path)
	rel, err := filepath.Rel(cwd, clean)
	if err != nil {
		return filepath.ToSlash(clean)
	}
	return filepath.ToSlash(rel)
}

func resolveInputPath(inputPath string) (string, error) {
	if strings.TrimSpace(inputPath) == "" {
		return "", fmt.Errorf("path cannot be empty")
	}

	resolved := filepath.Clean(inputPath)
	home, homeErr := os.UserHomeDir()

	if inputPath == "~" {
		if homeErr == nil {
			resolved = home
		}
	}

	if strings.HasPrefix(inputPath, "~/") || strings.HasPrefix(inputPath, "~\\") {
		if homeErr == nil {
			tail := strings.TrimPrefix(strings.TrimPrefix(inputPath, "~/"), "~\\")
			resolved = filepath.Join(home, tail)
		}
	}

	if pathExists(resolved) {
		return resolved, nil
	}

	// Common mistake: running from project dir with ./Downloads instead of home Downloads.
	if !filepath.IsAbs(inputPath) && (strings.HasPrefix(inputPath, "./") || strings.HasPrefix(inputPath, ".\\")) && homeErr == nil {
		tail := strings.TrimPrefix(strings.TrimPrefix(inputPath, "./"), ".\\")
		if tail != "" {
			homeCandidate := filepath.Join(home, tail)
			if pathExists(homeCandidate) {
				return homeCandidate, nil
			}
		}
	}

	cwd, cwdErr := os.Getwd()
	if cwdErr != nil {
		return "", fmt.Errorf("failed to access %q: path does not exist", inputPath)
	}

	return "", fmt.Errorf("failed to access %q: path does not exist (current directory: %s)", inputPath, filepath.ToSlash(cwd))
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func askDeleteConfirmation() (bool, error) {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("Delete duplicate files and keep one copy per group? (yes/no): ")
		input, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				normalized := strings.ToLower(strings.TrimSpace(input))
				if normalized == "yes" || normalized == "y" {
					return true, nil
				}
				if normalized == "no" || normalized == "n" || normalized == "" {
					return false, nil
				}
				return false, fmt.Errorf("invalid input %q; expected yes or no", normalized)
			}
			return false, fmt.Errorf("failed to read confirmation: %w", err)
		}

		normalized := strings.ToLower(strings.TrimSpace(input))
		if normalized == "yes" || normalized == "y" {
			return true, nil
		}
		if normalized == "no" || normalized == "n" {
			return false, nil
		}

		fmt.Println("Please type yes or no.")
	}
}

func deleteDuplicateFiles(groups map[string][]string, cwd string) ([]string, map[string]error) {
	deleted := make([]string, 0)
	failed := make(map[string]error)

	keys := make([]string, 0, len(groups))
	for hash := range groups {
		keys = append(keys, hash)
	}
	sort.Strings(keys)

	for _, hash := range keys {
		files := append([]string(nil), groups[hash]...)
		sort.Strings(files)

		if len(files) < 2 {
			continue
		}

		kept := choosePreferredOriginal(files)
		fmt.Printf("Keeping: %s\n", toRelativeSlashPath(kept, cwd))

		for _, candidate := range files {
			if candidate == kept {
				continue
			}
			if err := os.Remove(candidate); err != nil {
				failed[candidate] = err
				continue
			}
			deleted = append(deleted, candidate)
		}
	}

	return deleted, failed
}

func choosePreferredOriginal(files []string) string {
	best := files[0]

	for i := 1; i < len(files); i++ {
		candidate := files[i]
		if isPreferredOver(candidate, best) {
			best = candidate
		}
	}

	return best
}

func isPreferredOver(candidate string, current string) bool {
	candidateBase := strings.ToLower(filepath.Base(candidate))
	currentBase := strings.ToLower(filepath.Base(current))

	candidateLooksCopy := looksLikeCopyName(candidateBase)
	currentLooksCopy := looksLikeCopyName(currentBase)
	if candidateLooksCopy != currentLooksCopy {
		return !candidateLooksCopy
	}

	if len(candidateBase) != len(currentBase) {
		return len(candidateBase) < len(currentBase)
	}

	candidateInfo, candidateErr := os.Stat(candidate)
	currentInfo, currentErr := os.Stat(current)
	if candidateErr == nil && currentErr == nil {
		if !candidateInfo.ModTime().Equal(currentInfo.ModTime()) {
			return candidateInfo.ModTime().Before(currentInfo.ModTime())
		}
	}

	return strings.ToLower(candidate) < strings.ToLower(current)
}

func looksLikeCopyName(baseName string) bool {
	copyHints := []string{"copy", "duplicate", "(1)", "(2)", "_copy", "-copy", " copy"}
	for _, hint := range copyHints {
		if strings.Contains(baseName, hint) {
			return true
		}
	}
	return false
}

func isSkippableAccessError(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, fs.ErrPermission) || os.IsPermission(err) {
		return true
	}

	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "access is denied") || strings.Contains(msg, "permission denied")
}

func warnSkipped(path string, err error, showWarnings bool) {
	if !showWarnings {
		return
	}
	fmt.Fprintf(os.Stderr, "Skipping inaccessible path %q: %v\n", path, err)
}
