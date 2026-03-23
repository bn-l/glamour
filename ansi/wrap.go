package ansi

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// smartWrap wraps text using a two-width strategy: the first line is wrapped
// at firstWidth, and continuation lines are wrapped at subWidth. This produces
// better results for paragraphs that follow a prefix (e.g. list bullet) where
// the first line has less space than subsequent lines.
//
// If firstWidth and subWidth are equal this behaves identically to a single-
// pass wrap. ANSI formatting codes in the text are preserved across line
// breaks — the active style at the end of one wrapped line is re-applied at
// the start of the next.
func smartWrap(text string, firstWidth, subWidth int) string {
	if firstWidth <= 0 {
		return text
	}

	// Fast path: text fits on one line.
	if ansi.StringWidth(text) <= firstWidth {
		return text
	}

	// First pass: wrap to firstWidth.
	firstPass := ansi.Wordwrap(text, firstWidth, "")
	lines := strings.Split(firstPass, "\n")
	if len(lines) <= 1 {
		return firstPass
	}

	// Take the first line as-is.
	firstLine := lines[0]

	// Rejoin the remaining lines into a single string for re-wrapping.
	rest := strings.Join(lines[1:], " ")

	// Second pass: wrap continuation at subWidth.
	if subWidth <= 0 {
		subWidth = firstWidth
	}
	wrapped := ansi.Wordwrap(rest, subWidth, "")

	// Find the last active ANSI style from the first line so we can carry it
	// forward to continuation lines.
	activeStyle := findActiveANSIStyle(firstLine)

	subLines := strings.Split(wrapped, "\n")
	var b strings.Builder
	b.WriteString(firstLine)
	for _, sl := range subLines {
		b.WriteByte('\n')
		if activeStyle != "" {
			b.WriteString(activeStyle)
		}
		b.WriteString(sl)
		// Update the running style from this line.
		if s := findActiveANSIStyle(sl); s != "" {
			activeStyle = s
		}
	}
	return b.String()
}

// wrapWithHangingIndent wraps multi-line content (e.g. list items separated by
// newlines) where each item's continuation lines should be indented to align
// past the item marker (bullet, number, etc.).
//
// Each input line is wrapped independently. Continuation lines produced by
// wrapping get `indent` spaces prepended so they visually align with the text
// after the marker on the first line of each item.
func wrapWithHangingIndent(text string, width, indent int) string {
	lines := strings.Split(text, "\n")
	pad := strings.Repeat(" ", indent)

	var result []string
	for _, line := range lines {
		if ansi.StringWidth(line) == 0 {
			result = append(result, line)
			continue
		}

		// Wrap the line. First line gets full width; continuation lines
		// get reduced width to leave room for the hanging indent.
		subWidth := width - indent
		if subWidth <= 0 {
			subWidth = 1
		}
		wrapped := smartWrap(line, width, subWidth)

		wlines := strings.Split(wrapped, "\n")
		result = append(result, wlines[0])
		for _, wl := range wlines[1:] {
			result = append(result, pad+wl)
		}
	}

	return strings.Join(result, "\n")
}

// findActiveANSIStyle scans a string and returns the last SGR (Select Graphic
// Rendition) escape sequence found, which represents the "current" style at
// the end of the string. If the last SGR is a reset (\x1b[0m) or no SGR is
// found, an empty string is returned (there is nothing to carry forward).
func findActiveANSIStyle(s string) string {
	var last string
	i := 0
	for i < len(s) {
		// Look for ESC
		idx := strings.IndexByte(s[i:], '\x1b')
		if idx < 0 {
			break
		}
		pos := i + idx
		// Check for CSI (ESC [)
		if pos+1 < len(s) && s[pos+1] == '[' {
			// Find the terminating byte (letter)
			end := pos + 2
			for end < len(s) && ((s[end] >= '0' && s[end] <= '9') || s[end] == ';' || s[end] == ':') {
				end++
			}
			if end < len(s) && s[end] == 'm' {
				// This is an SGR sequence.
				seq := s[pos : end+1]
				last = seq
			}
			i = end + 1
		} else {
			i = pos + 1
		}
	}

	// If the last SGR is a reset, there's nothing to carry.
	if last == "\x1b[0m" || last == "\x1b[m" {
		return ""
	}
	return last
}
