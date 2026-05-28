package renamer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type RenameResult struct {
	OldName string
	NewName string
	Skipped bool  // true if old == new (no change neede)
	Err     error // non-nil if something went wrong
}

func getFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("could not read directory %q: %w", dir, err)
	}

	var files []string
	for _, entry := range entries {
		if entry.Type().IsRegular() {
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}
	return files, nil
}

func applyRename(oldPath, newPath string, dry bool) RenameResult {
	oldName := filepath.Base(oldPath)
	newName := filepath.Base(newPath)

	if oldName == newName {
		return RenameResult{OldName: oldName, NewName: newName, Skipped: true}
	}

	if dry {
		// Dry-run: report the intended change but do nothing
		return RenameResult{OldName: oldName, NewName: newName}
	}

	if err := os.Rename(oldPath, newPath); err != nil {
		return RenameResult{OldName: oldName, NewName: newName, Err: err}
	}

	return RenameResult{OldName: oldName, NewName: newName}
}

func printResults(results []RenameResult, dry bool) {
	if dry {
		fmt.Println("--- DRY RUN (no files were changed) ---")
	}

	renamed, skipped, failed := 0, 0, 0

	for _, r := range results {
		switch {
		case r.Err != nil:
			fmt.Printf(" x ERROR: %s → %s (%v)\n", r.OldName, r.NewName, r.Err)
			failed++
		case r.Skipped:
			fmt.Printf(" - SKIP: %s (no change)\n", r.OldName)
			skipped++
		default:
			if dry {
				fmt.Printf(" → WOULD: %s → %s\n", r.OldName, r.NewName)
			} else {
				fmt.Printf("  ✓ RENAMED: %s → %s\n", r.OldName, r.NewName)
			}
			renamed++
		}
	}
	fmt.Printf("\nDone. Rename: %d | Skipped: %d | Failed: %d\n", renamed, skipped, failed)
}

func AddPrefix(dir, prefix string, dry bool) {
	files, err := getFiles(dir)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	var results []RenameResult
	for _, oldPath := range files {
		dir := filepath.Dir(oldPath)
		oldName := filepath.Base(oldPath)
		newName := prefix + oldName
		newPath := filepath.Join(dir, newName)
		results = append(results, applyRename(oldPath, newPath, dry))
	}
	printResults(results, dry)
}

func AddSuffix(dir, suffix string, dry bool) {
	files, err := getFiles(dir)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	var results []RenameResult
	for _, oldPath := range files {
		fileDir := filepath.Dir(oldPath)
		oldName := filepath.Base(oldPath)
		ext := filepath.Ext(oldName)             // ".pdf"
		stem := strings.TrimSuffix(oldName, ext) // "report"
		newName := stem + suffix + ext           // "report_final.pdf"
		newPath := filepath.Join(fileDir, newName)
		results = append(results, applyRename(oldPath, newPath, dry))
	}

	printResults(results, dry)
}

func ReplaceInName(dir, oldStr, newStr string, dry bool) {
	files, err := getFiles(dir)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	var results []RenameResult
	for _, oldPath := range files {
		fileDir := filepath.Dir(oldPath)
		oldName := filepath.Base(oldPath)
		newName := strings.ReplaceAll(oldName, oldStr, newStr)
		newPath := filepath.Join(fileDir, newName)
		results = append(results, applyRename(oldPath, newPath, dry))
	}

	printResults(results, dry)
}

func RenameSequence(dir, base string, dry bool) {
	files, err := getFiles(dir)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	var results []RenameResult
	for i, oldPath := range files {
		fileDir := filepath.Dir(oldPath)
		oldName := filepath.Base(oldPath)
		ext := filepath.Ext(oldName)
		// i starts at 0, so we add 1 for human-friendly numbering
		newName := fmt.Sprintf("%s%d%s", base, i+1, ext)
		newPath := filepath.Join(fileDir, newName)
		results = append(results, applyRename(oldPath, newPath, dry))
	}

	printResults(results, dry)
}

func ChangeExtension(dir, fromExt, toExt string, dry bool) {
	files, err := getFiles(dir)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	var results []RenameResult
	for _, oldPath := range files {
		fileDir := filepath.Dir(oldPath)
		oldName := filepath.Base(oldPath)
		ext := filepath.Ext(oldName)

		// Skip files that don't have the target extension
		if !strings.EqualFold(ext, fromExt) {
			continue
		}

		stem := strings.TrimSuffix(oldName, ext)
		newName := stem + toExt
		newPath := filepath.Join(fileDir, newName)
		results = append(results, applyRename(oldPath, newPath, dry))
	}

	printResults(results, dry)
}
