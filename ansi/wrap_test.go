package ansi

import (
	"testing"
)

func TestFindActiveANSIStyle(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "no ANSI codes",
			input: "hello world",
			want:  "",
		},
		{
			name:  "ends with reset",
			input: "\x1b[1mhello\x1b[0m",
			want:  "",
		},
		{
			name:  "ends with short reset",
			input: "\x1b[1mhello\x1b[m",
			want:  "",
		},
		{
			name:  "active bold",
			input: "\x1b[1mhello",
			want:  "\x1b[1m",
		},
		{
			name:  "active color",
			input: "\x1b[38;5;252msome text",
			want:  "\x1b[38;5;252m",
		},
		{
			name:  "multiple codes last wins",
			input: "\x1b[1mhello \x1b[38;5;203mworld",
			want:  "\x1b[38;5;203m",
		},
		{
			name:  "reset then new style",
			input: "\x1b[1mhello\x1b[0m \x1b[3mitalic",
			want:  "\x1b[3m",
		},
		{
			name:  "empty string",
			input: "",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findActiveANSIStyle(tt.input)
			if got != tt.want {
				t.Errorf("findActiveANSIStyle(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestSmartWrap(t *testing.T) {
	tests := []struct {
		name       string
		text       string
		firstWidth int
		subWidth   int
		want       string
	}{
		{
			name:       "fits on one line",
			text:       "hello world",
			firstWidth: 20,
			subWidth:   20,
			want:       "hello world",
		},
		{
			name:       "zero width returns text",
			text:       "hello world",
			firstWidth: 0,
			subWidth:   0,
			want:       "hello world",
		},
		{
			name:       "basic wrap same widths",
			text:       "the quick brown fox jumps over the lazy dog",
			firstWidth: 20,
			subWidth:   20,
			want:       "the quick brown fox\njumps over the lazy\ndog",
		},
		{
			name:       "two-width wrap narrower first line",
			text:       "the quick brown fox jumps over the lazy dog",
			firstWidth: 15,
			subWidth:   25,
			want:       "the quick brown\nfox jumps over the lazy\ndog",
		},
		{
			name:       "preserves ANSI across wrap",
			text:       "\x1b[1mthe quick brown fox jumps over the lazy dog\x1b[0m",
			firstWidth: 20,
			subWidth:   20,
			// ansi.Wordwrap preserves ANSI codes; smartWrap carries the
			// active style forward to continuation lines.
			want:       "\x1b[1mthe quick brown fox\n\x1b[1mjumps over the lazy\n\x1b[1mdog\x1b[0m",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := smartWrap(tt.text, tt.firstWidth, tt.subWidth)
			if got != tt.want {
				t.Errorf("smartWrap() =\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestWrapWithHangingIndent(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		width  int
		indent int
		want   string
	}{
		{
			name:   "short items no wrap needed",
			text:   "• item one\n• item two",
			width:  40,
			indent: 2,
			want:   "• item one\n• item two",
		},
		{
			name:   "wraps with hanging indent",
			text:   "• this is a long item that needs wrapping at the terminal width",
			width:  30,
			indent: 2,
			want:   "• this is a long item that\n  needs wrapping at the\n  terminal width",
		},
		{
			name:   "multiple items one wraps",
			text:   "• short\n• this is a long item that needs wrapping at the terminal width\n• end",
			width:  30,
			indent: 2,
			want:   "• short\n• this is a long item that\n  needs wrapping at the\n  terminal width\n• end",
		},
		{
			name:   "preserves empty lines",
			text:   "• item one\n\n• item two",
			width:  40,
			indent: 2,
			want:   "• item one\n\n• item two",
		},
		{
			name:   "ordered list wider indent",
			text:   "1. this is a long item that needs wrapping at the terminal width",
			width:  30,
			indent: 3,
			want:   "1. this is a long item that\n   needs wrapping at the\n   terminal width",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wrapWithHangingIndent(tt.text, tt.width, tt.indent)
			if got != tt.want {
				t.Errorf("wrapWithHangingIndent() =\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}
