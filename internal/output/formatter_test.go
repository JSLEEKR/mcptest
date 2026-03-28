package output

import (
	"testing"
)

func TestNewFormatter(t *testing.T) {
	tests := []struct {
		format string
		want   string
	}{
		{"text", "*output.TextFormatter"},
		{"json", "*output.JSONFormatter"},
		{"junit", "*output.JUnitFormatter"},
		{"", "*output.TextFormatter"},
		{"invalid", "*output.TextFormatter"},
	}

	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			f := NewFormatter(tt.format)
			if f == nil {
				t.Fatal("expected non-nil formatter")
			}
			// Type check.
			switch tt.format {
			case "json":
				if _, ok := f.(*JSONFormatter); !ok {
					t.Error("expected JSONFormatter")
				}
			case "junit":
				if _, ok := f.(*JUnitFormatter); !ok {
					t.Error("expected JUnitFormatter")
				}
			default:
				if _, ok := f.(*TextFormatter); !ok {
					t.Error("expected TextFormatter")
				}
			}
		})
	}
}
