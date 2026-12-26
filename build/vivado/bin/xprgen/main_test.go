package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"text/template"
)

func TestAppendTo(t *testing.T) {
	tests := []struct {
		name         string
		fl           FileLib
		initialSV    []FileLib
		initialV     []FileLib
		initialVHDL  []FileLib
		initialOther []FileLib
		wantSV       []FileLib
		wantV        []FileLib
		wantVHDL     []FileLib
		wantOther    []FileLib
		wantErr      bool
	}{
		{
			name:   "SystemVerilog file",
			fl:     FileLib{Name: "test.sv"},
			wantSV: []FileLib{{Name: "test.sv"}},
		},
		{
			name:  "Verilog file",
			fl:    FileLib{Name: "test.v"},
			wantV: []FileLib{{Name: "test.v"}},
		},
		{
			name:     "VHDL file 1",
			fl:       FileLib{Name: "test.vhd"},
			wantVHDL: []FileLib{{Name: "test.vhd"}},
		},
		{
			name:     "VHDL file 2",
			fl:       FileLib{Name: "test.vhdl"},
			wantVHDL: []FileLib{{Name: "test.vhdl"}},
		},
		{
			name:      "Other file",
			fl:        FileLib{Name: "test.txt"},
			wantOther: []FileLib{{Name: "test.txt"}},
		},
		{
			name:    "Empty filename",
			fl:      FileLib{Name: ""},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sv := tt.initialSV
			v := tt.initialV
			vhdl := tt.initialVHDL
			other := tt.initialOther

			err := AppendTo(&sv, &v, &vhdl, &other, tt.fl)
			if (err != nil) != tt.wantErr {
				t.Errorf("AppendTo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !reflect.DeepEqual(sv, tt.wantSV) {
				t.Errorf("AppendTo() sv = %v, want %v", sv, tt.wantSV)
			}
			if !reflect.DeepEqual(v, tt.wantV) {
				t.Errorf("AppendTo() v = %v, want %v", v, tt.wantV)
			}
			if !reflect.DeepEqual(vhdl, tt.wantVHDL) {
				t.Errorf("AppendTo() vhdl = %v, want %v", vhdl, tt.wantVHDL)
			}
			if !reflect.DeepEqual(other, tt.wantOther) {
				t.Errorf("AppendTo() other = %v, want %v", other, tt.wantOther)
			}
		})
	}
}

func TestRepeatedString(t *testing.T) {
	rs := RepeatedString{}

	if !rs.Empty() {
		t.Errorf("expected Empty() to be true")
	}

	if err := rs.Set("val1"); err != nil {
		t.Errorf("Set() returned error: %v", err)
	}

	if rs.Empty() {
		t.Errorf("expected Empty() to be false after Set()")
	}

	if err := rs.Set("val2"); err != nil {
		t.Errorf("Set() returned error: %v", err)
	}

	str := rs.String()
	if str != "val1,val2" {
		t.Errorf("expected 'val1,val2', got %q", str)
	}
}

func TestWriteFile(t *testing.T) {
	tmpDir := t.TempDir()

	tpl := template.Must(template.New("test").Parse("Project: {{.Project}}"))

	tests := []struct {
		name    string
		fn      string
		tpl     *template.Template
		xpr     *XPRBinding
		wantErr bool
		wantStr string
		verify  func(t *testing.T, fn string)
	}{
		{
			name: "empty filename",
			fn:   "",
			tpl:  template.Must(template.New("test").Parse("{{.Project}}")),
			xpr:  &XPRBinding{Project: "test_proj"},
		},
		{
			name: "successful write",
			fn:   filepath.Join(tmpDir, "output.txt"),
			tpl:  template.Must(template.New("test").Parse("Project: {{.Project}}")),
			xpr:  &XPRBinding{Project: "test_proj"},
			wantStr: "Project: test_proj",
		},
		{
			name: "successful write with verify",
			fn:   filepath.Join(tmpDir, "output_verify.txt"),
			tpl:  template.Must(template.New("test").Parse("Project: {{.Project}}")),
			xpr:  &XPRBinding{Project: "test_proj"},
			verify: func(t *testing.T, fn string) {
				content, err := os.ReadFile(fn)
				if err != nil {
					t.Fatalf("failed to read output file: %v", err)
				}
				want := "Project: test_proj"
				if string(content) != want {
					t.Errorf("file content = %q, want %q", string(content), want)
				}
			},
		},
		{
			name:    "create file error",
			fn:      filepath.Join(tmpDir, "nonexistent_dir", "output.txt"),
			tpl:     template.Must(template.New("test").Parse("{{.Project}}")),
			xpr:     &XPRBinding{Project: "test_proj"},
			wantErr: true,
		},
		{
			name: "template execution error",
			fn:   filepath.Join(tmpDir, "template_err.txt"),
			// Using a function that returns an error to cause execution error.
			tpl:     template.Must(template.New("test").Funcs(template.FuncMap{"fail": func() (string, error) { return "", errors.New("template fail") }}).Parse("{{fail}}")),
			xpr:     &XPRBinding{},
			wantErr: true,
		},
		{
			name:    "success",
			fn:      filepath.Join(tmpDir, "out.txt"),
			xpr:     &XPRBinding{Project: "TestProj"},
			wantErr: false,
			wantStr: "Project: TestProj",
		},
		{
			name:    "invalid path",
			fn:      filepath.Join(tmpDir, "nonexistent", "out.txt"),
			wantErr: true,
		},
		{
			name: "template execution error via missingkey",
			fn:   filepath.Join(tmpDir, "error_missingkey.txt"),
			tpl:  template.Must(template.New("error").Option("missingkey=error").Parse("{{.NonExistent}}")),
			xpr:  &XPRBinding{Project: "TestProj"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			currTpl := tpl
			if tt.tpl != nil {
				currTpl = tt.tpl
			}
			err := WriteFile(tt.fn, currTpl, tt.xpr)
			if (err != nil) != tt.wantErr {
				t.Errorf("WriteFile() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && tt.fn != "" {
				if tt.verify != nil {
					tt.verify(t, tt.fn)
				} else if tt.wantStr != "" {
					b, err := os.ReadFile(tt.fn)
					if err != nil {
						t.Fatalf("failed to read file: %v", err)
					}
					if string(b) != tt.wantStr {
						t.Errorf("file content = %q, want %q", string(b), tt.wantStr)
					}
				}
			}
		})
	}
}

func TestRun(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name       string
		args       []string
		wantErr    bool
		wantErrStr string
	}{
		{
			name: "success no files generated",
			args: []string{
				"--project-name", "TestProject",
			},
			wantErr: false,
		},
		{
			name:    "invalid flag",
			args:    []string{"--invalid-flag"},
			wantErr: true,
		},
		{
			name:       "invalid library file format",
			args:       []string{"--library-file", "invalid_format"},
			wantErr:    true,
			wantErrStr: "invalid format for library-file",
		},
		{
			name: "success with file output",
			args: []string{
				"--project-name", "TestProject",
				"--out-xpr", filepath.Join(tmpDir, "out.xpr"),
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}

			err := run(tt.args, stdout, stderr)
			if (err != nil) != tt.wantErr {
				t.Errorf("run() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.wantErrStr != "" {
				if !strings.Contains(err.Error(), tt.wantErrStr) {
					t.Errorf("run() error = %v, want containing %v", err, tt.wantErrStr)
				}
			}
		})
	}
}

func TestRunCLI(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name: "success",
			args: []string{
				"xprgen",
				"--project-name", "TestProject",
			},
			wantErr: false,
		},
		{
			name: "error from run",
			args: []string{
				"xprgen",
				"--invalid-flag",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}
			err := runCLI(tt.args, stdout, stderr)
			if (err != nil) != tt.wantErr {
				t.Errorf("runCLI() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// The place-and-route template fails the run when write_bitstream fails,
// and writes a placeholder only when --placeholder-bitstream asks for it.
func TestPnrTemplateBitstreamFailure(t *testing.T) {
	tpl := filepath.Join(os.Getenv("TEST_SRCDIR"), "_main", "build", "vivado", "pnr_batch.tcl.template")
	if _, err := os.Stat(tpl); err != nil {
		t.Fatalf("template not in runfiles: %v", err)
	}
	tests := []struct {
		name        string
		extra       []string
		want, avoid string
	}{
		{
			name:  "default fails",
			want:  "    puts \"ERROR: write_bitstream failed: $err\"\n    exit 1",
			avoid: "Placeholder",
		},
		{
			name:  "placeholder on request",
			extra: []string{"--placeholder-bitstream"},
			want:  "Placeholder, not a bitstream",
			avoid: "exit 1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "pnr.tcl")
			args := append([]string{
				"xprgen",
				"--custom-template", tpl,
				"--custom-filename", out,
				"--bitstream", "top.bit",
			}, tt.extra...)
			if err := runCLI(args, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
				t.Fatalf("runCLI: %v", err)
			}
			b, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			got := string(b)
			i := strings.Index(got, "write_bitstream -force top.bit")
			if i < 0 {
				t.Fatalf("no write_bitstream line in:\n%s", got)
			}
			block := got[i:]
			if j := strings.Index(block, "\n}\n"); j >= 0 {
				block = block[:j]
			}
			if !strings.Contains(block, tt.want) {
				t.Errorf("want %q in:\n%s", tt.want, block)
			}
			if strings.Contains(block, tt.avoid) {
				t.Errorf("did not want %q in:\n%s", tt.avoid, block)
			}
		})
	}
}

// The synthesis template gives each define to synth_design as a
// -verilog_define, quoted for Tcl, and each generic as a -generic.
// synth_design reads the value of -verilog_define as a Tcl list, so each
// define is a list of one element: else it is split at its spaces.
func TestSynthTemplateDefines(t *testing.T) {
	tpl := filepath.Join(os.Getenv("TEST_SRCDIR"), "_main", "build", "vivado", "synth_batch.tcl.template")
	if _, err := os.Stat(tpl); err != nil {
		t.Fatalf("template not in runfiles: %v", err)
	}
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "none",
			want: []string{"synth_design -top top -part part"},
		},
		{
			name: "defines, generics and options",
			args: []string{
				"--define", "FPGA_XILINX=1",
				"--define", "SUM=a  + b[0]",
				"--define", "EMPTY=",
				"--generic", "WIDTH=8",
				"--synth-design-options", "-flatten_hierarchy none",
			},
			want: []string{
				`synth_design -top top -part part  \`,
				`  -generic   WIDTH=8   \`,
				`  -verilog_define [list FPGA_XILINX=1]  \`,
				`  -verilog_define [list SUM=a\ \ +\ b\[0\]]  \`,
				`  -verilog_define [list EMPTY=]  -flatten_hierarchy none`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "synth.tcl")
			args := append([]string{
				"xprgen",
				"--custom-template", tpl,
				"--custom-filename", out,
				"--top-name", "top",
				"--part", "part",
			}, tt.args...)
			if err := runCLI(args, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
				t.Fatalf("runCLI: %v", err)
			}
			b, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			// The lines of every synth_design command in the script.
			var got []string
			inside := false
			for _, line := range strings.Split(string(b), "\n") {
				if inside || strings.HasPrefix(line, "synth_design ") {
					got = append(got, strings.TrimRight(line, " "))
					inside = strings.HasSuffix(line, `\`)
				}
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("synth_design command:\n got %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestTclWord(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", "{}"},
		{"A=1", "A=1"},
		{"A=", "A="},
		{"A", "A"},
		{`S="a b"`, `S=\"a\ b\"`},
		{"OPEN={", `OPEN=\{`},
		{"CLOSE=}; exit", `CLOSE=\}\;\ exit`},
		{`END=\`, `END=\\`},
		{"V=$x[y]", `V=\$x\[y\]`},
		{"N=a\n\tb", `N=a\n\tb`},
		{"R=a\rb", `R=a\rb`},
		{"H=#(4)", `H=\#(4)`},
		{"C={4{1'b1}}", `C=\{4\{1'b1\}\}`},
	}
	for _, tt := range tests {
		if got := tclWord(tt.in); got != tt.want {
			t.Errorf("tclWord(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
