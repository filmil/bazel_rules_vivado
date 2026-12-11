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
//   - .xdc .tcl: Vivado constraints and Tcl. A `#` comment where a
//     command starts is removed, as Tcl reads it: a backslash at its end
//     continues it. Whitespace between words becomes one space; text
//     inside braces, quotes or brackets is kept exactly, newlines
//     included, except for comments inside brackets.
//
// CRLF line ends become LF first.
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
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if lang == XDC {
		return normalizeXDC(text)
	}
	return cleanLines(lexHDL(text, lang), lang == Verilog)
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
	// directive tells whether the current line holds a Verilog compiler
	// directive, or is a continued line of one.
	directive := false
	n := len(text)
	for i := 0; i < n; {
		c := text[i]
		rest := text[i:]
		switch {
		case c == '\n':
			s := out.String()
			directive = directive && strings.HasSuffix(s, "\\")
			out.WriteByte('\n')
			i++
		case lang == Verilog && strings.HasPrefix(rest, "`\""):
			// A SystemVerilog macro string, `"...`", in which `\`" is a
			// quote.
			j := scanMacroString(text, i)
			out.WriteString(verbatim(text[i:j]))
			i = j
		case lang == Verilog && c == '`' && isDirective(rest[1:]):
			directive = true
			out.WriteByte(c)
			i++
		case c == '"':
			j := scanString(text, i, lang)
			out.WriteString(verbatim(text[i:j]))
			i = j
		case lang == Verilog && c == '\\' && (i+1 == n || text[i+1] == '\n'):
			// A backslash at the end of a line continues a macro.
			out.WriteByte('\\')
			i++
		case lang == Verilog && c == '\\':
			// An escaped identifier runs to the next whitespace, which ends
			// it. The space is always written, so that the identifier ends
			// the same way whatever follows it.
			j := i + 1
			for j < n && !isSpace(text[j]) {
				j++
			}
			out.WriteString(text[i:j])
			out.WriteByte(' ')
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
		case lang == VHDL && c == '\'' && i+2 < n && text[i+2] == '\'' && !afterName(out.String()):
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
			case directive && endsLine(comment):
				// The comment's newline ends the directive.
				out.WriteByte('\n')
				directive = false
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

// endsLine tells whether a block comment has a newline that is not
// continued by a backslash.
func endsLine(comment string) bool {
	for k := 0; k < len(comment); k++ {
		if comment[k] == '\n' && (k == 0 || comment[k-1] != '\\') {
			return true
		}
	}
	return false
}

// vhdlReserved holds the VHDL reserved words. A tick after one of them
// starts a character literal, as in `when '1'`, not an attribute.
var vhdlReserved = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`abs access after alias all and architecture
		array assert assume attribute begin block body buffer bus case component
		configuration constant context cover default disconnect downto else
		elsif end entity exit fairness file for force function generate generic
		group guarded if impure in inertial inout is label library linkage
		literal loop map mod nand new next nor not null of on open or others out
		package parameter port postponed private procedure process property
		protected pure range record register reject release rem report restrict
		return rol ror select sequence severity shared signal sla sll sra srl
		strong subtype then to transport type unaffected units until use
		variable view vmode vprop vunit wait when while with xnor xor`) {
		vhdlReserved[w] = true
	}
}

// afterName tells whether a tick written next, after the text written so
// far, follows a name or a closing bracket, perhaps after whitespace, which
// makes it an attribute or qualification tick. A reserved word is not a
// name. Only the last four lines of the written text that hold more than
// whitespace are read, with their kept comments removed, so a word inside
// a comment does not count.
func afterName(written string) bool {
	start := len(written)
	for lines := 0; start > 0 && lines < 4; start-- {
		if written[start-1] == '\n' && strings.TrimSpace(lineAt(written, start)) != "" {
			lines++
		}
	}
	tail := withoutVHDLComments(written[start:])
	k := len(tail)
	for k > 0 && isSpace(tail[k-1]) {
		k--
	}
	if k == 0 {
		return false
	}
	switch p := tail[k-1]; {
	case p == ')' || p == ']' || p == '\\':
		// A closing bracket, or the end of an extended identifier.
		return true
	case !isWordByte(p):
		return false
	}
	w := k
	for w > 0 && isWordByte(tail[w-1]) {
		w--
	}
	return !vhdlReserved[strings.ToLower(tail[w:k])]
}

// lineAt returns the line of text that starts at i.
func lineAt(text string, i int) string {
	if j := strings.IndexByte(text[i:], '\n'); j >= 0 {
		return text[i : i+j]
	}
	return text[i:]
}

// withoutVHDLComments returns VHDL text, whole lines of it, with its
// comments replaced by a space. Strings, character literals and extended
// identifiers are kept. Kept multi-line comments have no newlines in the
// written text, so each line can be read on its own.
func withoutVHDLComments(text string) string {
	var out strings.Builder
	n := len(text)
	for i := 0; i < n; {
		c := text[i]
		switch {
		case c == '"' || c == '\\':
			// A string, or an extended identifier: to the matching close.
			j := i + 1
			for j < n && text[j] != '\n' {
				if text[j] == c {
					if j+1 < n && text[j+1] == c {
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
		case c == '\'' && i+2 < n && text[i+2] == '\'' && !tickAfterName(out.String()):
			// A character literal; a tick after a name is not one.
			out.WriteString(text[i : i+3])
			i += 3
		case strings.HasPrefix(text[i:], "--"):
			for i < n && text[i] != '\n' {
				i++
			}
			out.WriteByte(' ')
		case strings.HasPrefix(text[i:], "/*"):
			j := strings.Index(text[i+2:], "*/")
			if j < 0 {
				i = n
			} else {
				i += j + 4
			}
			out.WriteByte(' ')
		default:
			out.WriteByte(c)
			i++
		}
	}
	return out.String()
}

// verilogDirectives are the compiler directives of Verilog and
// SystemVerilog. A newline ends each of them, unless a backslash continues
// it.
var verilogDirectives = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`begin_keywords celldefine
		default_nettype define else elsif end_keywords endcelldefine endif
		ifdef ifndef include line nounconnected_drive pragma resetall
		timescale unconnected_drive undef undefineall`) {
		verilogDirectives[w] = true
	}
}

// isDirective tells whether text, just after a backtick, names a compiler
// directive.
func isDirective(text string) bool {
	k := 0
	for k < len(text) && isWordByte(text[k]) {
		k++
	}
	return verilogDirectives[text[:k]]
}

// scanMacroString returns the index just past the macro string at i, which
// starts with `" and ends with the next `" that is not part of `\`".
func scanMacroString(text string, i int) int {
	n := len(text)
	j := i + 2
	for j < n {
		switch {
		case strings.HasPrefix(text[j:], "`\\`\""):
			j += 4
		case strings.HasPrefix(text[j:], "`\""):
			return j + 2
		case text[j] == '\n' && text[j-1] != '\\':
			return j
		default:
			j++
		}
	}
	return j
}

// tickAfterName tells whether a tick after text follows a name or a
// closing bracket on the same line, which makes it an attribute or
// qualification tick.
func tickAfterName(text string) bool {
	k := len(text)
	for k > 0 && (text[k-1] == ' ' || text[k-1] == '\t') {
		k--
	}
	if k == 0 {
		return false
	}
	p := text[k-1]
	if p == ')' || p == ']' || p == '\\' {
		return true
	}
	if !isWordByte(p) {
		return false
	}
	w := k
	for w > 0 && isWordByte(text[w-1]) {
		w--
	}
	return !vhdlReserved[strings.ToLower(text[w:k])]
}

func isWordByte(c byte) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// verbatim protects a token's newlines from cleanLines.
func verbatim(token string) string {
	return strings.ReplaceAll(token, "\n", keepNewline)
}

// cleanLines trims the lines and drops the empty ones. With verilog, a
// line that ends with a backslash continues a macro, so an empty line after
// it is kept, because it ends the macro; and a space after a final
// backslash is kept, because it ends an escaped identifier.
func cleanLines(text string, verilog bool) string {
	var kept []string
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.Trim(line, " \t\r")
		if verilog && strings.HasSuffix(trimmed, "\\") && strings.TrimRight(line, " \t\r") != line {
			trimmed += " "
		}
		if trimmed != "" || (verilog && len(kept) > 0 && strings.HasSuffix(kept[len(kept)-1], "\\")) {
			kept = append(kept, trimmed)
		}
	}
	if len(kept) == 0 {
		return ""
	}
	return strings.ReplaceAll(strings.Join(kept, "\n")+"\n", keepNewline, "\n")
}

// normalizeXDC removes Tcl comments, empty commands, the semicolons that
// end commands, and the whitespace around and between words.
//
// It reads the text as Tcl does. A command ends at a newline or a
// semicolon outside braces, quotes and brackets. A `#` where a command
// starts begins a comment, which runs to the end of the line, or further
// when the line ends with a backslash. A backslash escapes the character
// after it. A quote or a brace opens a word only at the word's start, as
// in Tcl. Text inside braces or quotes, and braced variable names, are
// copied exactly. Inside brackets the text is copied too, except for
// comments where a command starts.
func normalizeXDC(text string) string {
	var out, cmd strings.Builder
	n := len(text)
	// stack holds what closes each open brace, quote or bracket, innermost
	// last.
	var stack []byte
	sep := false      // a space is due before the next character
	wordStart := true // the next character starts a word
	// inner tells whether the next character starts a command inside
	// the innermost brackets.
	inner := false
	put := func(b ...byte) {
		if sep {
			cmd.WriteByte(' ')
			sep = false
		}
		cmd.Write(b)
	}
	end := func() {
		if cmd.Len() > 0 {
			out.WriteString(cmd.String())
			out.WriteByte('\n')
		}
		cmd.Reset()
		sep = false
		wordStart = true
	}
	for i := 0; i < n; {
		c := text[i]
		closer := byte(0)
		if len(stack) > 0 {
			closer = stack[len(stack)-1]
		}
		switch {
		case c == '\\' && i+1 < n && text[i+1] == '\n' && closer == 0:
			// A continued line: Tcl reads the backslash, the newline and
			// the next line's indentation as one separator.
			i += 2
			for i < n && (text[i] == ' ' || text[i] == '\t') {
				i++
			}
			sep = cmd.Len() > 0
			wordStart = true
		case c == '\\' && i+1 < n && text[i+1] == '\n' && closer == ']':
			// A continued line inside brackets separates words.
			put(c, '\n')
			wordStart = true
			i += 2
		case c == '\\':
			inner = false
			if i+1 < n {
				put(c, text[i+1])
			} else {
				put(c)
			}
			wordStart = false
			i += 2
		case (closer == 0 && c == '#' && cmd.Len() == 0) || (closer == ']' && c == '#' && inner):
			// A comment: skip to the end of the line that is not continued.
			for i < n && text[i] != '\n' {
				if text[i] == '\\' {
					i++
				}
				i++
			}
		case c == '$' && i+1 < n && text[i+1] == '{' && closer != '}':
			// A braced variable name runs to the next closing brace, and
			// is copied exactly.
			j := strings.IndexByte(text[i+2:], '}')
			if j < 0 {
				j = n - i - 2
			} else {
				j++
			}
			put([]byte(text[i : i+2+j])...)
			wordStart = false
			inner = false
			i += 2 + j
		case closer == 0 && (c == '\n' || c == ';'):
			end()
			i++
		case closer == 0 && (c == ' ' || c == '\t'):
			// Tcl splits words on any run of whitespace, so one space does.
			sep = cmd.Len() > 0
			wordStart = true
			i++
		case closer == '}':
			// Inside braces only braces count.
			expand := false
			if c == '{' {
				stack = append(stack, '}')
			} else if c == '}' {
				stack = stack[:len(stack)-1]
				// {*} expands the word right after it, which then starts
				// a word of its own.
				expand = strings.HasSuffix(cmd.String(), "{*")
			}
			put(c)
			wordStart = expand
			inner = false
			i++
		case c == closer:
			// The end of a quoted word or of a bracketed command.
			stack = stack[:len(stack)-1]
			put(c)
			wordStart = false
			inner = false
			i++
		case c == '[':
			stack = append(stack, ']')
			put(c)
			wordStart = true
			inner = true
			i++
		case closer != '"' && wordStart && (c == '"' || c == '{'):
			if c == '"' {
				stack = append(stack, '"')
			} else {
				stack = append(stack, '}')
			}
			put(c)
			wordStart = false
			inner = false
			i++
		default:
			// Inside brackets, whitespace and semicolons separate words,
			// and a newline or a semicolon starts a command.
			space := c == ' ' || c == '\t' || c == '\n' || c == ';'
			wordStart = closer == ']' && space
			if c == '\n' || c == ';' {
				inner = closer == ']'
			} else if !space {
				inner = false
			}
			put(c)
			i++
		}
	}
	end()
	return out.String()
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
