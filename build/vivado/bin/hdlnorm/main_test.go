package main

import (
	"os"
	"path/filepath"
	"testing"
)

func same(t *testing.T, lang Language, a, b string) {
	t.Helper()
	if na, nb := Normalize(a, lang), Normalize(b, lang); na != nb {
		t.Errorf("not the same:\n%q -> %q\n%q -> %q", a, na, b, nb)
	}
}

func is(t *testing.T, lang Language, in, want string) {
	t.Helper()
	if got := Normalize(in, lang); got != want {
		t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
	}
}

func TestVerilogComments(t *testing.T) {
	is(t, Verilog, "assign a = b; // note\n", "assign a = b;\n")
	same(t, Verilog, "a;\nb;\n", "a;\n// new\n\n   b;\n")
	same(t, Verilog, "always @(posedge clk) begin\n", "always @(posedge clk) /* n */ begin\n")
	is(t, Verilog, "a\n/* one\ntwo */ b\n", "a\nb\n")
}

func TestVerilogKept(t *testing.T) {
	for _, src := range []string{
		"wire w; // synthesis translate_off\n",
		"wire w; /* synopsys full_case */\n",
		"initial $display(\"a // b /* c */  d\");\n",
		"wire \\a//b ;\n",
		"(* keep *) wire w;\n",
		"/* synthesis\n  keep\n\n */\n",
	} {
		is(t, Verilog, src, src)
	}
}

func TestVerilogMacroContinuation(t *testing.T) {
	is(t, Verilog, "`define X a \\\n  b\nwire w;\n", "`define X a \\\nb\nwire w;\n")
}

func TestVHDLComments(t *testing.T) {
	is(t, VHDL, "a <= b; -- note\n", "a <= b;\n")
	same(t, VHDL, "a <= b;\n", "  -- comment\n\na  <=  b;  -- x\n")
	is(t, VHDL, "a /* x */ b\n", "a b\n")
}

func TestVHDLKept(t *testing.T) {
	for _, src := range []string{
		"-- synthesis translate_off\n",
		"-- pragma translate_on\n",
		"report \"a -- b\";\n",
		"report \"say \"\"hi\"\" -- x\";\n",
		"x <= '-';\n",
		"if clk'event and clk = '1' then\n",
		"y <= std_logic'('1');\n",
		"signal \\a--b\\ : bit;\n",
	} {
		is(t, VHDL, src, src)
	}
}

func TestVHDLAttributeTickNotLiteral(t *testing.T) {
	// clk'a' would be wrong to read as a literal; here the tick follows a
	// name, so the -- after it is a comment.
	is(t, VHDL, "x <= s'length; -- c\n", "x <= s'length;\n")
}

func TestXDC(t *testing.T) {
	is(t, XDC, "# c\nset_property A B [get_ports x] ;# n\n\n  create_clock -period 10 [get_ports clk]\n",
		"set_property A B [get_ports x]\ncreate_clock -period 10 [get_ports clk]\n")
	same(t, XDC, "set_property A B [get_ports x]\n", "set_property A B [get_ports x]; # new note\n# more\n")
	is(t, XDC, "set_property X {a#b} [current_design]\n", "set_property X {a#b} [current_design]\n")
	is(t, XDC, "set_property X \"a  b\" [current_design]\n", "set_property X \"a  b\" [current_design]\n")
}

func TestLanguageOf(t *testing.T) {
	for name, want := range map[string]Language{
		"a.v": Verilog, "a.SV": Verilog, "a.vhd": VHDL, "b.vhdl": VHDL, "c.xdc": XDC, "d.tcl": XDC,
	} {
		if got, ok := LanguageOf(name); !ok || got != want {
			t.Errorf("LanguageOf(%q) = %v, %v", name, got, ok)
		}
	}
	if _, ok := LanguageOf("x.mem"); ok {
		t.Errorf("LanguageOf(x.mem) should be unknown")
	}
}

func TestVerilogCRLF(t *testing.T) {
	// A macro continued over CRLF line ends stays continued.
	is(t, Verilog, "`define X a \\\r\n  b\r\nwire w;\r\n", "`define X a \\\nb\nwire w;\n")
	// A backslash in a string before CRLF does not end the string early.
	same(t, Verilog, "initial $display(\"a\\\\\");\n", "initial $display(\"a\\\\\"); // c\r\n")
	same(t, Verilog, "a;\nb;\n", "a;\r\n\r\nb;\r\n")
}

func TestVerilogEscapedIdentifierAtLineEnd(t *testing.T) {
	// An escaped identifier that ends with a backslash, at the end of a
	// line, normalizes the same with or without a comment after it.
	same(t, Verilog, "wire \\a\\\nwire b;\n", "wire \\a\\ // c\nwire b;\n")
	same(t, Verilog, "wire \\a\\\nwire b;\n", "wire \\a\\\n\n// c\nwire b;\n")
}

func TestVerilogBlockComments(t *testing.T) {
	// Outside a directive, a block comment over several lines is a space.
	same(t, Verilog, "a /* note */ b;\n", "a /* long\nnote */ b;\n")
	// Inside a continued macro, it is a space too.
	is(t, Verilog, "`define M a /* c1 \\\n c2 */ b\nwire w;\n", "`define M a b\nwire w;\n")
	// A newline in it ends a directive, as it did in the source.
	is(t, Verilog, "`define M 1 /* c\n*/ wire w;\n", "`define M 1\nwire w;\n")
}

func TestVHDLExtendedIdentifierAtLineEnd(t *testing.T) {
	same(t, VHDL, "signal \\a--b\\\n: bit;\n", "signal \\a--b\\  -- c\n\n: bit;\n")
	is(t, VHDL, "signal \\a\\ -- c\n\n: bit;\n", "signal \\a\\\n: bit;\n")
}

func TestVHDLCharacterLiteralAfterKeyword(t *testing.T) {
	for _, src := range []string{
		"when'-'=>\n",
		"return'\"';\n",
		"x <= a and'1';\n",
	} {
		is(t, VHDL, src, src)
	}
	is(t, VHDL, "when'-'=> -- c\n", "when'-'=>\n")
}

func TestVHDLQualificationTick(t *testing.T) {
	// A tick after a name, or after an extended identifier, qualifies; the
	// parenthesis after it is not a character literal.
	for _, src := range []string{
		"y <= std_logic '('-');\n",
		"y <= \\my_type\\'('-');\n",
	} {
		is(t, VHDL, src, src)
	}
}

func TestXDCQuotingAndBraces(t *testing.T) {
	for _, src := range []string{
		"set_property X {a;#b} [current_design]\n",
		"set_property X \"a; #b\" [current_design]\n",
		"set_property X a\\;\n",
		"proc p {} {\n  # kept\n\n  puts x\n}\n",
	} {
		is(t, XDC, src, src)
	}
	// A comment continued by a backslash goes as a whole.
	is(t, XDC, "# a \\\nset_property A B [x]\nset_property C D [y]\n", "set_property C D [y]\n")
	// A command continued over lines is one line.
	same(t, XDC, "create_clock -period 10 [get_ports clk]\n", "create_clock -period 10 \\\n    [get_ports clk] ;# c\n")
	same(t, XDC, "a\nb\n", "a; b;\r\n")
}

func TestPlaceholderLeavesFileAlone(t *testing.T) {
	src := "a /* x */ b\x00\n"
	is(t, Verilog, src, src)
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	for _, c := range []struct{ name, in, want string }{
		{"a.v", "a; // c\n", "a;\n"},
		{"a.tcl", "# c\nputs x\n", "puts x\n"},
		{"a.mem", "00 // kept\n", "00 // kept\n"},
	} {
		in := write(c.name, c.in)
		out := filepath.Join(dir, "out-"+c.name)
		if err := run([]string{in, out}); err != nil {
			t.Fatalf("run(%s): %v", c.name, err)
		}
		got, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != c.want {
			t.Errorf("run(%s) wrote %q, want %q", c.name, got, c.want)
		}
	}
	if err := run([]string{"only-one"}); err == nil {
		t.Errorf("run with one argument should fail")
	}
	if err := run([]string{filepath.Join(dir, "missing.v"), filepath.Join(dir, "o.v")}); err == nil {
		t.Errorf("run on a missing file should fail")
	}
}

func TestXDCEscapedSpace(t *testing.T) {
	// An escaped space is part of its word; the space after it separates.
	is(t, XDC, "puts a\\ \nputs b\n", "puts a\\ \nputs b\n")
	is(t, XDC, "puts a\\   b\n", "puts a\\  b\n")
}

func TestXDCBracketsInQuotes(t *testing.T) {
	src := "puts \"a=[join $x \";\"]  b\"\n"
	is(t, XDC, src, src)
	// A quote or a brace inside a word is a plain character.
	is(t, XDC, "puts a\"b ;# c\nputs x{y  z\n", "puts a\"b\nputs x{y z\n")
	same(t, XDC, "set_property A [get_ports {a b}]\n", "set_property  A  [get_ports {a b}] ;# n\n")
}

func TestVHDLTickAfterComment(t *testing.T) {
	// The word before a tick inside a comment does not make it an attribute.
	is(t, VHDL, "x <= -- quote\n '\"'; -- note\n", "x <=\n'\"';\n")
	// A block comment before a qualification tick does not hide the name.
	is(t, VHDL, "y <= std_logic /* t */ '('-');\n", "y <= std_logic '('-');\n")
}

func TestVerilogDirectiveMidLine(t *testing.T) {
	is(t, Verilog, "wire a; `define M 1 /* c\n*/ wire b;\n", "wire a; `define M 1\nwire b;\n")
	// A macro use is not a directive.
	same(t, Verilog, "x = `M /* c */ + 1;\n", "x = `M /* long\nc */ + 1;\n")
}

func TestVerilogMacroString(t *testing.T) {
	src := "`define S(x) `\"a `\\`\" b  c`\"\n"
	is(t, Verilog, src, src)
	is(t, Verilog, "`define S(x) `\"a  b`\" // note\n", "`define S(x) `\"a  b`\"\n")
}

func TestXDCExpansion(t *testing.T) {
	for _, src := range []string{
		"cmd {*}{a; #b}\n",
		"cmd {*}\"a; #b\"\n",
	} {
		is(t, XDC, src, src)
	}
}

func TestXDCInsideBrackets(t *testing.T) {
	// A comment where a command starts inside brackets goes, with any
	// quote or bracket in it.
	is(t, XDC, "set x [\n # note: \"a\n get_ports clk\n]\nputs y\n", "set x [\n \n get_ports clk\n]\nputs y\n")
	is(t, XDC, "set x [get_ports clk; # port ]\n]\nputs y\n", "set x [get_ports clk; \n]\nputs y\n")
	// A continued line inside brackets still lets a quote open a word.
	src := "set x [get_ports \\\n\"bus[0]\"]\nputs y\n"
	is(t, XDC, src, src)
}

func TestVerilogMultiLineString(t *testing.T) {
	src := "initial $display(\"a\\\nb  c\");\n"
	is(t, Verilog, src, src)
}

func TestVHDLTickAfterKeptComments(t *testing.T) {
	for _, src := range []string{
		"report \"--\"; y <= std_logic\n'('-');\n",
		"y <= std_logic -- synthesis foo\n'('-');\n",
		"y <= std_logic /* synthesis foo */ '('-');\n",
	} {
		is(t, VHDL, src, src)
	}
}

func TestRound4(t *testing.T) {
	// Blank and comment lines between a type mark and its tick.
	is(t, VHDL, "y <= std_logic\n-- 1\n-- 2\n-- 3\n-- 4\n\n'('-');\n", "y <= std_logic\n'('-');\n")
	// A qualification before a kept pragma, then a character literal.
	is(t, VHDL, "y <= std_logic'('-') & -- synthesis foo\n'\"'; -- c\n", "y <= std_logic'('-') & -- synthesis foo\n'\"';\n")
	// Multi-line block comments in VHDL.
	is(t, VHDL, "a /* x\ny */ b;\n", "a b;\n")
	src := "/* synthesis\n keep */ a;\n"
	is(t, VHDL, src, src)
	// Tcl braced variable names.
	for _, src := range []string{
		"puts ${a; #b}\n",
		"puts ${a  b}\n",
		"puts \"${a\"b}\"\n",
	} {
		is(t, XDC, src, src)
	}
	// An even number of backslashes does not continue a comment.
	is(t, XDC, "# a \\\\\nputs b\n", "puts b\n")
	// An empty line after a continued macro ends it, and is kept.
	is(t, Verilog, "`define M a \\\n\nwire w;\n", "`define M a \\\n\nwire w;\n")
}

func TestVHDLTickContext(t *testing.T) {
	for _, src := range []string{
		// A newline between an earlier type mark and its tick.
		"y <= std_logic\n'('\"') & -- synthesis foo\n'\"' & \"a -- b\";\n",
		// Words that are names in VHDL-93 and 2008.
		"y <= view'('\"') & \"a -- b\";\n",
		"y <= default'('\"') & \"a -- b\";\n",
		// Many kept comments between a type mark and its tick.
		"y <= std_logic\n-- pragma a\n-- pragma b\n-- pragma c\n-- pragma d\n-- pragma e\n'('\"') & \"a -- b\";\n",
		// A quote after an operator, and after a string.
		"y <= \"a\" & '\"' & \"b -- c\";\n",
		"y <= a(0)'('\"') & \"a -- b\";\n",
	} {
		is(t, VHDL, src, src)
	}
}

func TestProtectedFilesUnchanged(t *testing.T) {
	for _, c := range []struct {
		lang Language
		src  string
	}{
		{Verilog, "module m; // c\r\n`pragma protect data_block\r\nab//cd/*ef==\r\n"},
		{Verilog, "  `protect begin_protected\nab//cd==\n"},
		{Verilog, "//pragma protect begin_protected\n//ab  cd//\n"},
		{VHDL, "a; -- c\n`protect data_block\nab--cd/*==\n"},
	} {
		is(t, c.lang, c.src, c.src)
	}
	// The word alone does not protect a file.
	is(t, Verilog, "wire protect; // protect it\n", "wire protect;\n")
	is(t, VHDL, "-- protect it\na;\n", "a;\n")
}

func TestVerilogEscapedIdentifierInMacro(t *testing.T) {
	// The backslash before the newline may continue the macro.
	src := "`define M \\foo\\\nbar\nwire w;\n"
	is(t, Verilog, src, src)
	is(t, Verilog, "`define M \\foo // c\nwire w;\n", "`define M \\foo\nwire w;\n")
}
