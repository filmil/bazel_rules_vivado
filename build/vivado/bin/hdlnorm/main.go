// hdlnorm writes a copy of an HDL or XDC file without the parts that do not
// change the design: ordinary comments, empty lines and extra whitespace.
//
// vivado_synthesis2 and vivado_place_and_route2 give Vivado these copies
// instead of the sources. An edit that changes only comments or layout then
// produces the same copy as before, so Bazel finds the Vivado action's
// inputs unchanged and takes its result from the cache.
//
// The language comes from the file name's extension:
//
//   - .v .vh .sv .svh: Verilog and SystemVerilog. `//` and `/* */`
//     comments are removed. Strings and escaped identifiers are kept.
//   - .vhd .vhdl: VHDL. `--` and VHDL-2008 `/* */` comments are removed.
//     Strings, character literals and extended identifiers are kept.
//   - .xdc .tcl: Vivado constraints. A `#` comment at the start of a
//     command, or after a semicolon, is removed. Arguments are kept as
//     they are, spaces included.
//
// A comment whose text starts with synthesis, synopsys, pragma,
// translate_off, translate_on, rtl_synthesis or yosys changes what
// synthesis does, so it is kept, exactly as written.
//
// Line numbers are not kept. Vivado's messages give lines of the copy.
//
// Usage: hdlnorm <input> <output>
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// pragma matches the start of a comment that affects synthesis.
var pragma = regexp.MustCompile(`(?i)^\s*(synthesis|synopsys|pragma|translate_off|translate_on|rtl_synthesis|yosys)\b`)

// keepNewline stands for a newline inside a kept token, such as a
// multi-line pragma comment, while lines are cleaned up.
const keepNewline = "\x00"

// Language says which lexical rules apply to a file.
type Language int

const (
	// Verilog covers Verilog and SystemVerilog.
	Verilog Language = iota
	// VHDL covers all VHDL revisions.
	VHDL
	// XDC covers Vivado constraint files and Tcl.
	XDC
)

// LanguageOf picks the language from a file name.
//
// Args:
//
//	name: a file name or path.
//
// Returns the language, and false if the extension is not known.
func LanguageOf(name string) (Language, bool) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".v", ".vh", ".sv", ".svh":
		return Verilog, true
	case ".vhd", ".vhdl":
		return VHDL, true
	case ".xdc", ".tcl":
		return XDC, true
	}
	return Verilog, false
}

// Normalize removes what does not change the design from a file's text.
//
// Args:
//
//	text: the file's contents.
//	lang: the file's language.
//
// Returns the normalized text: no ordinary comments, no empty lines, and
// for HDL, each run of spaces and tabs collapsed to one space.
func Normalize(text string, lang Language) string {
	if strings.Contains(text, keepNewline) {
		// The placeholder would be ambiguous; leave the file as it is.
		return text
	}
	if lang == XDC {
		return normalizeXDC(text)
	}
	return cleanLines(lexHDL(text, lang), true)
}

// lexHDL removes comments and collapses whitespace in Verilog or VHDL.
func lexHDL(text string, lang Language) string {
	var out strings.Builder
	space := func() {
		s := out.String()
		if len(s) > 0 && s[len(s)-1] != ' ' {
			out.WriteByte(' ')
		}
	}
	n := len(text)
	for i := 0; i < n; {
		c := text[i]
		rest := text[i:]
		switch {
		case c == '"':
			j := scanString(text, i, lang)
			out.WriteString(verbatim(text[i:j]))
			i = j
		case lang == Verilog && c == '\\' && (i+1 == n || text[i+1] == '\n'):
			// A backslash at the end of a line continues a macro.
			out.WriteByte('\\')
			i++
		case lang == Verilog && c == '\\':
			// An escaped identifier runs to the next whitespace.
			j := i + 1
			for j < n && !isSpace(text[j]) {
				j++
			}
			out.WriteString(text[i:j])
			i = j
		case lang == VHDL && c == '\\':
			// An extended identifier runs to the next unpaired backslash.
			j := i + 1
			for j < n && text[j] != '\n' {
				if text[j] == '\\' {
					if j+1 < n && text[j+1] == '\\' {
						j += 2
						continue
					}
					j++
					break
				}
				j++
			}
			out.WriteString(text[i:j])
			i = j
		case lang == VHDL && c == '\'' && i+2 < n && text[i+2] == '\'' && !afterName(text, i):
			// A character literal, such as '1' or '-'.
			out.WriteString(text[i : i+3])
			i += 3
		case (lang == Verilog && strings.HasPrefix(rest, "//")) ||
			(lang == VHDL && strings.HasPrefix(rest, "--")):
			j := strings.IndexByte(rest, '\n')
			if j < 0 {
				j = len(rest)
			}
			if pragma.MatchString(rest[2:j]) {
				out.WriteString(rest[:j])
			}
			i += j
		case strings.HasPrefix(rest, "/*"):
			j := strings.Index(rest[2:], "*/")
			end := len(rest)
			if j >= 0 {
				end = j + 4
			}
			comment := rest[:end]
			switch {
			case pragma.MatchString(comment[2:]):
				out.WriteString(verbatim(comment))
			case strings.Contains(comment, "\n"):
				out.WriteByte('\n')
			default:
				space()
			}
			i += end
		case c == ' ' || c == '\t' || c == '\r':
			for i < n && (text[i] == ' ' || text[i] == '\t' || text[i] == '\r') {
				i++
			}
			space()
		default:
			out.WriteByte(c)
			i++
		}
	}
	return out.String()
}

// scanString returns the index just past the string literal at i.
func scanString(text string, i int, lang Language) int {
	n := len(text)
	j := i + 1
	for j < n && text[j] != '\n' {
		switch {
		case lang == Verilog && text[j] == '\\' && j+1 < n:
			j += 2
		case text[j] == '"' && lang == VHDL && j+1 < n && text[j+1] == '"':
			j += 2 // "" inside a VHDL string
		case text[j] == '"':
			return j + 1
		default:
			j++
		}
	}
	return j
}

// afterName tells whether the tick at i follows a name or a closing
// bracket, which makes it an attribute or qualification tick.
func afterName(text string, i int) bool {
	if i == 0 {
		return false
	}
	p := text[i-1]
	return p == '_' || p == ')' || p == ']' ||
		(p >= '0' && p <= '9') || (p >= 'a' && p <= 'z') || (p >= 'A' && p <= 'Z')
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// verbatim protects a token's newlines from cleanLines.
func verbatim(token string) string {
	return strings.ReplaceAll(token, "\n", keepNewline)
}

// cleanLines trims the lines and drops the empty ones, except an empty
// line after a line that ends with a backslash, which ends a continued
// macro. With hdl, a space after a final backslash is kept, because it
// ends an escaped identifier.
func cleanLines(text string, hdl bool) string {
	var kept []string
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.Trim(line, " \t\r")
		if hdl && strings.HasSuffix(trimmed, "\\") && strings.TrimRight(line, " \t\r") != line {
			trimmed += " "
		}
		if trimmed != "" || (len(kept) > 0 && strings.HasSuffix(kept[len(kept)-1], "\\")) {
			kept = append(kept, trimmed)
		}
	}
	if len(kept) == 0 {
		return ""
	}
	return strings.ReplaceAll(strings.Join(kept, "\n")+"\n", keepNewline, "\n")
}

// xdcComment matches a comment after a command: a semicolon, then #.
var xdcComment = regexp.MustCompile(`;\s*#.*$`)

// normalizeXDC removes Tcl comments, trailing semicolons and indentation.
func normalizeXDC(text string) string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		code := strings.TrimSpace(line)
		if strings.HasPrefix(code, "#") {
			continue
		}
		code = xdcComment.ReplaceAllString(code, "")
		code = strings.TrimRight(code, " \t;")
		lines = append(lines, code)
	}
	return cleanLines(strings.Join(lines, "\n"), false)
}

func run(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: hdlnorm <input> <output>")
	}
	lang, ok := LanguageOf(args[0])
	data, err := os.ReadFile(args[0])
	if err != nil {
		return fmt.Errorf("reading %s: %w", args[0], err)
	}
	out := string(data)
	if ok {
		out = Normalize(out, lang)
	}
	if err := os.WriteFile(args[1], []byte(out), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", args[1], err)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "hdlnorm:", err)
		os.Exit(1)
	}
}
