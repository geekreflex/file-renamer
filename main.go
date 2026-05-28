package main

import (
	"file-renamer/renamer"
	"flag"
	"fmt"
	"os"
)

func main() {
	// --- Define subcommands ---
	// Each subcommand gets its own FlagSet (its own set of flags)
	prefixCmd := flag.NewFlagSet("prefix", flag.ExitOnError)
	suffixCmd := flag.NewFlagSet("suffix", flag.ExitOnError)
	replaceCmd := flag.NewFlagSet("replace", flag.ExitOnError)
	sequenceCmd := flag.NewFlagSet("sequence", flag.ExitOnError)
	extCmd := flag.NewFlagSet("ext", flag.ExitOnError)

	// --- Flags for each subcommand ---
	// Prefix
	prefixDir := prefixCmd.String("dir", ".", "Directory containing files")
	prefixValue := prefixCmd.String("value", "", "Prefix to add")
	prefixDry := prefixCmd.Bool("dry", false, "Preview changes without renaming")

	// suffix
	suffixDir := suffixCmd.String("dir", ".", "Directory containing files")
	suffixValue := suffixCmd.String("value", "", "Suffix to add (before extension)")
	suffixDry := suffixCmd.Bool("dry", false, "Preview changes without renaming")

	// replace
	replaceDir := replaceCmd.String("dir", ".", "Directory containing files")
	replaceOld := replaceCmd.String("old", "", "Text to find")
	replaceNew := replaceCmd.String("new", "", "Text to replace with")
	replaceDry := replaceCmd.Bool("dry", false, "Preview changes without renaming")

	// sequence
	sequenceDir := sequenceCmd.String("dir", ".", "Directory containing files")
	sequenceBase := sequenceCmd.String("base", "file", "Base name (e.g. 'photo' → photo1, photo2)")
	sequenceDry := sequenceCmd.Bool("dry", false, "Preview changes without renaming")

	// ext
	extDir := extCmd.String("dir", ".", "Directory containing files")
	extFrom := extCmd.String("from", "", "Extension to change from (e.g. .txt)")
	extTo := extCmd.String("to", "", "Extension to change to (e.g. .md)")
	extDry := extCmd.Bool("dry", false, "Preview changes without renaming")

	// --- Guard: require a subcommand ---
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	// --- Route to the right subcommand ---
	switch os.Args[1] {
	case "prefix":
		prefixCmd.Parse(os.Args[2:])
		if *prefixValue == "" {
			fmt.Println("Error: -value is required")
			prefixCmd.Usage()
			os.Exit(1)
		}
		renamer.AddPrefix(*prefixDir, *prefixValue, *prefixDry)

	case "suffix":
		suffixCmd.Parse(os.Args[2:])
		if *suffixValue == "" {
			fmt.Println("Error: -value is required")
			suffixCmd.Usage()
			os.Exit(1)
		}
		renamer.AddSuffix(*suffixDir, *suffixValue, *suffixDry)

	case "replace":
		replaceCmd.Parse(os.Args[2:])
		if *replaceOld == "" {
			fmt.Println("Error: -old is required")
			replaceCmd.Usage()
			os.Exit(1)
		}
		renamer.ReplaceInName(*replaceDir, *replaceOld, *replaceNew, *replaceDry)

	case "sequence":
		sequenceCmd.Parse(os.Args[2:])
		renamer.RenameSequence(*sequenceDir, *sequenceBase, *sequenceDry)

	case "ext":
		extCmd.Parse(os.Args[2:])
		if *extFrom == "" || *extTo == "" {
			fmt.Println("Error: both -from and -to are required")
			extCmd.Usage()
			os.Exit(1)
		}
		renamer.ChangeExtension(*extDir, *extFrom, *extTo, *extDry)

	default:
		fmt.Printf("Unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}

}

func printUsage() {
	fmt.Println(`file-renamer - a CLI tool to batch rename files
	
	Usage:
		file-renamer <command> [flags]
	Commands:
		prefix     Add a prefix to filenames
		suffix     Add a suffix to filenames (before the extension)
		replace    Find and replace text in filenames
		sequence   Rename files as base1, base2, base3...
		ext        Change file extensions

	Use -dry on any command to preview without making changes.

	Examples:
		file-renamer prefix -dir ./photos -value "2024_"
		file-renamer suffix -dir ./docs -value "_final"
		file-renamer replace -dir ./docs -old "draft" -new "final"
		file-renamer sequence -dir ./imgs -base "photo"
		file-renamer ext -dir ./notes -from .txt -to .md
	`)
}
