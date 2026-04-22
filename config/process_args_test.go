package config

import (
	"reflect"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		want      *ParsedArgs
		wantError bool
	}{
		{
			name: "no args shows help",
			args: []string{},
			want: &ParsedArgs{Command: "help"},
		},
		{
			name: "scan defaults path to dot",
			args: []string{"scan"},
			want: &ParsedArgs{Command: "scan", MinSize: 0, JSON: false, Paths: []string{"."}},
		},
		{
			name: "parse scan options",
			args: []string{"scan", ".", "-r", "-m", "10KB", "-e", "jpg,png", "-x", "./vendor", "--json", "--no-color"},
			want: &ParsedArgs{
				Command:   "scan",
				Recursive: true,
				MinSize:   10240,
				Ext:       []string{"jpg", "png"},
				Exclude:   []string{"./vendor"},
				JSON:      true,
				NoColor:   true,
				Paths:     []string{"."},
			},
		},
		{
			name: "parse min-size MB",
			args: []string{"scan", "-m", "2MB"},
			want: &ParsedArgs{Command: "scan", MinSize: 2097152, JSON: false, Paths: []string{"."}},
		},
		{
			name: "short flag group",
			args: []string{"-r", "."},
			want: &ParsedArgs{Command: "scan", Recursive: true, MinSize: 0, JSON: false, Paths: []string{"."}},
		},
		{
			name:      "unknown option errors",
			args:      []string{"--wat"},
			wantError: true,
		},
		{
			name:      "missing min-size value errors",
			args:      []string{"scan", "-m"},
			wantError: true,
		},
		{
			name:      "invalid min-size errors",
			args:      []string{"scan", "-m", "-1"},
			wantError: true,
		},
		{
			name:      "version rejects extra args",
			args:      []string{"--version", "."},
			wantError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseArgs(tc.args)
			if tc.wantError {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ParseArgs() mismatch\nwant: %#v\ngot:  %#v", tc.want, got)
			}
		})
	}
}
