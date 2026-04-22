package command

import "fmt"

func ShowHelp() {
	useColor := true
	printBanner(useColor)

	printSectionTitle(useColor, "USAGE")
	fmt.Println("  dupliscan [command] [options] [paths...]")
	fmt.Println()

	printSectionTitle(useColor, "COMMANDS")
	fmt.Printf("  %-18s %s\n", "scan", "Scan for duplicate files (default behavior)")
	fmt.Printf("  %-18s %s\n", "help", "Show this help message")
	fmt.Printf("  %-18s %s\n", "version", "Show tool version")
	fmt.Println()

	printSectionTitle(useColor, "OPTIONS")
	fmt.Printf("  %-18s %s\n", "-h, --help", "Show help")
	fmt.Printf("  %-18s %s\n", "-v, --version", "Show version")
	fmt.Printf("  %-18s %s\n", "-r, --recursive", "Scan directories recursively")
	fmt.Printf("  %-18s %s\n", "-m, --min-size N", "Ignore files smaller than N (e.g. 512KB, 10MB)")
	fmt.Printf("  %-18s %s\n", "-e, --ext LIST", "Include only extensions, e.g. jpg,png,pdf")
	fmt.Printf("  %-18s %s\n", "-x, --exclude P", "Exclude a path (can be repeated)")
	fmt.Printf("  %-18s %s\n", "--json", "Output duplicate groups as JSON")
	fmt.Printf("  %-18s %s\n", "--no-color", "Disable color output in scan UI")
	fmt.Println()

	printSectionTitle(useColor, "EXAMPLES")
	fmt.Println("  dupliscan scan .")
	fmt.Println("  dupliscan scan ~/Documents --recursive")
	fmt.Println("  dupliscan scan ./Downloads --min-size 10MB --ext jpg,png")
	fmt.Println("  dupliscan scan . --exclude ./node_modules --exclude ./vendor")
	fmt.Println("  dupliscan scan ~/Documents --json")
	fmt.Println()

	printSectionTitle(useColor, "FLOW")
	fmt.Println("  1. Scan and hash files")
	fmt.Println("  2. Group duplicates by content hash")
	fmt.Println("  3. Ask yes/no before deleting extra copies")
	fmt.Println()
}
