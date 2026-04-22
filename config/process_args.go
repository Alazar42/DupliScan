package config

import (
	"errors"
	"fmt"
	"melkam/dupliscan/command"
	"strconv"
	"strings"
)

type ParsedArgs struct {
	Command   string
	Recursive bool
	MinSize   int64
	Ext       []string
	Exclude   []string
	JSON      bool
	NoColor   bool
	Paths     []string
}

func ProcessArgs(args []string) {
	parsed, err := ParseArgs(args)
	if err != nil {
		fmt.Printf("Error: %v\n\n", err)
		command.ShowHelp()
		return
	}

	switch parsed.Command {
	case "help":
		command.ShowHelp()
	case "version":
		command.ShowVersion()
	case "scan":
		err := command.Scan(command.ScanOptions{
			Recursive: parsed.Recursive,
			MinSize:   parsed.MinSize,
			Ext:       parsed.Ext,
			Exclude:   parsed.Exclude,
			JSON:      parsed.JSON,
			NoColor:   parsed.NoColor,
			Paths:     parsed.Paths,
		})
		if err != nil {
			fmt.Printf("Scan error: %v\n", err)
		}
	}
}

func ParseArgs(args []string) (*ParsedArgs, error) {
	if len(args) == 0 {
		return &ParsedArgs{Command: "help"}, nil
	}

	parsed := &ParsedArgs{
		Command: "scan",
		MinSize: 0,
	}

	knownCommands := map[string]bool{
		"scan":    true,
		"help":    true,
		"version": true,
	}

	for i := 0; i < len(args); i++ {
		token := args[i]

		if token == "--" {
			if i == len(args)-1 {
				break
			}
			parsed.Paths = append(parsed.Paths, args[i+1:]...)
			break
		}

		if !strings.HasPrefix(token, "-") {
			if knownCommands[token] {
				if parsed.Command != "scan" || len(parsed.Paths) > 0 {
					if parsed.Command == token {
						return nil, fmt.Errorf("duplicate command %q", token)
					}
					return nil, fmt.Errorf("multiple commands are not allowed: %q", token)
				}

				parsed.Command = token
				continue
			}

			parsed.Paths = append(parsed.Paths, token)
			continue
		}

		switch token {
		case "-h", "--help":
			parsed.Command = "help"
		case "-v", "--version":
			parsed.Command = "version"
		case "-r", "--recursive":
			parsed.Recursive = true
		case "--json":
			parsed.JSON = true
		case "--no-color":
			parsed.NoColor = true
		case "-m", "--min-size":
			if i+1 >= len(args) {
				return nil, errors.New("missing value for --min-size")
			}

			i++
			value, err := parseMinSize(args[i])
			if err != nil {
				return nil, err
			}
			parsed.MinSize = value
		case "-e", "--ext":
			if i+1 >= len(args) {
				return nil, errors.New("missing value for --ext")
			}

			i++
			extList := splitCSV(args[i])
			if len(extList) == 0 {
				return nil, errors.New("--ext requires at least one extension")
			}
			parsed.Ext = append(parsed.Ext, extList...)
		case "-x", "--exclude":
			if i+1 >= len(args) {
				return nil, errors.New("missing value for --exclude")
			}

			i++
			excludePath := strings.TrimSpace(args[i])
			if excludePath == "" {
				return nil, errors.New("--exclude cannot be empty")
			}
			parsed.Exclude = append(parsed.Exclude, excludePath)
		default:
			if strings.HasPrefix(token, "--") {
				return nil, fmt.Errorf("unknown option %q", token)
			}

			// Allow short flag groups like -rv where each flag is a boolean flag.
			if len(token) > 2 {
				if err := applyShortFlagGroup(parsed, token[1:]); err == nil {
					continue
				}
			}

			return nil, fmt.Errorf("unknown option %q", token)
		}
	}

	if parsed.Command == "scan" && len(parsed.Paths) == 0 {
		parsed.Paths = []string{"."}
	}

	parsed.Ext = dedupeStrings(parsed.Ext)
	parsed.Exclude = dedupeStrings(parsed.Exclude)

	if err := validateFinalArgs(parsed); err != nil {
		return nil, err
	}

	return parsed, nil
}

func splitCSV(input string) []string {
	parts := strings.Split(input, ",")
	out := make([]string, 0, len(parts))

	for _, p := range parts {
		normalized := strings.TrimSpace(strings.TrimPrefix(strings.ToLower(p), "."))
		if normalized != "" {
			out = append(out, normalized)
		}
	}

	return out
}

func applyShortFlagGroup(parsed *ParsedArgs, flags string) error {
	for _, flag := range flags {
		switch flag {
		case 'h':
			parsed.Command = "help"
		case 'v':
			parsed.Command = "version"
		case 'r':
			parsed.Recursive = true
		default:
			return fmt.Errorf("unknown short option -%c", flag)
		}
	}

	return nil
}

func validateFinalArgs(parsed *ParsedArgs) error {
	if parsed.Command == "version" {
		hasScanInputs := parsed.Recursive || parsed.MinSize > 0 || len(parsed.Ext) > 0 || len(parsed.Exclude) > 0 || parsed.JSON || parsed.NoColor || len(parsed.Paths) > 0
		if hasScanInputs {
			return errors.New("version command does not accept scan options or paths")
		}
	}

	return nil
}

func dedupeStrings(values []string) []string {
	if len(values) == 0 {
		return values
	}

	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))

	for _, v := range values {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}

	return out
}

func parseMinSize(input string) (int64, error) {
	value := strings.TrimSpace(strings.ToUpper(input))
	if value == "" {
		return 0, errors.New("invalid --min-size value: empty input")
	}

	multiplier := int64(1)
	numberPart := value

	switch {
	case strings.HasSuffix(value, "KB"):
		multiplier = 1024
		numberPart = strings.TrimSpace(strings.TrimSuffix(value, "KB"))
	case strings.HasSuffix(value, "MB"):
		multiplier = 1024 * 1024
		numberPart = strings.TrimSpace(strings.TrimSuffix(value, "MB"))
	case strings.HasSuffix(value, "GB"):
		multiplier = 1024 * 1024 * 1024
		numberPart = strings.TrimSpace(strings.TrimSuffix(value, "GB"))
	case strings.HasSuffix(value, "B"):
		multiplier = 1
		numberPart = strings.TrimSpace(strings.TrimSuffix(value, "B"))
	}

	if numberPart == "" {
		return 0, fmt.Errorf("invalid --min-size value %q; expected formats like 512KB, 10MB, 1GB, or raw bytes", input)
	}

	n, err := strconv.ParseInt(numberPart, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid --min-size value %q; expected formats like 512KB, 10MB, 1GB, or raw bytes", input)
	}

	return n * multiplier, nil
}
