package main

import "testing"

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
		"a.v": Verilog, "a.SV": Verilog, "a.vhd": VHDL, "b.vhdl": VHDL, "c.xdc": XDC,
	} {
		if got, ok := LanguageOf(name); !ok || got != want {
			t.Errorf("LanguageOf(%q) = %v, %v", name, got, ok)
		}
	}
	if _, ok := LanguageOf("x.mem"); ok {
		t.Errorf("LanguageOf(x.mem) should be unknown")
	}
}
