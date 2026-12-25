// xprgen generates a Vivado (fka Xilinx) project file.
//
// The project file is the basis on which Vivado tools operate,
// so though it's weird from the perspective of software compilation
// tools, we're pretty much stuck with it.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"strings"
	"text/template"
)

const (
	SystemVerilogExtension = ".sv"
	VerilogExtension       = ".v"
	VHDLExtension1         = ".vhd"
	VHDLExtension2         = ".vhdl"
)

type XPRBinding struct {
	// Project name.
	Project string
	// Fileset name.
	Fileset string
	// Top entity name.
	Top string
	// Verilog properties to set.
	VerilogProperties []string
	// VHDL generics to set
	VHDLGenerics []string
	// The list of pure Verilog files to load.
	VerilogFiles []FileLib
	// The list of SystemVerilog files to load.
	SystemVerilogFiles []FileLib
	// The list of SystemVerilog headers to load.
	VerilogHeaders []string
	// VerilogIncludeDirs is a list of include dirs to load.
	VerilogIncludeDirs []string
	// VHDLFiles is a list of VHDL files to load.
	VHDLFiles []FileLib
	// OtherFiles is a list of generic files to load.
	OtherFiles []FileLib
	// XDCFiles is a list of constraints (.xdc files) to use.
	XDCFiles []string
	// PWD is the working directory.
	PWD string
	// OutXpr is the name of the Vivado project file (.xpr) that will be generated.
	OutXpr string
	// Part is the designator of the FPGA part to be programmed.
	// For example, "xc7a200tfbg484-2"
	Part string
	// VHDLStandard is the standard of language to use, e.g. "2008" (also the
	// default).
	VHDLStandard string
	// LoadDcp file is the checkpoint file for a previous step, if any.
	LoadDcpFile string
	// SaveDcp file is the checkpoint file for this step, if specified.
	SaveDcpFile string
	// BistreamName is an optional name of the bitstream to generate.
	BitstreamName string
	// PlaceholderBitstream: when write_bitstream fails, write a text
	// placeholder under BitstreamName and go on, instead of failing.
	PlaceholderBitstream bool

	TimingSummaryFile, UtilizationFile, DRCFile string
	SynthFileName, PnrFileName, CustomFileName  string
	ProbesFile                                  string

	// PlaceDesignOptions are appended to `place_design` line.
	PlaceDesignOptions string
	// PostPlaceDesignOptions are appended after `place_design` line.
	PostPlaceDesign []string
	// RouteDesignOptions are appended to `route_design` line.
	RouteDesignOptions string
	// PostRouteDesign are appended after `route_design` line.
	PostRouteDesign []string

	// SynthDesignOptions are appended to `synth_design` line.
	SynthDesignOptions string
	// PostSynthDesign are appended after `synth_design` line.
	PostSynthDesign []string
}

var _ flag.Value = (*RepeatedString)(nil)

type RepeatedString struct {
	values []string
}

func (s RepeatedString) Empty() bool {
	return len(s.values) == 0
}

func (s *RepeatedString) Set(v string) error {
	s.values = append(s.values, v)
	return nil
}

func (s *RepeatedString) String() string {
	return strings.Join(s.values, ",")
}

func WriteFile(fn string, tpl *template.Template, xpr *XPRBinding) error {
	if fn == "" {
		return nil
	}
	f, err := os.Create(fn)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			log.Printf("warning: close %s: %v", fn, err)
		}
	}()
	if err := tpl.Execute(f, xpr); err != nil {
		return fmt.Errorf("execute template: %w", err)
	}

	return nil
}

type FileLib struct {
	// A file name.
	Name string
	// If empty, the library is "work" or whatever "current" is.
	Library string
}

func (fl FileLib) IsIPGen() bool {
	return strings.HasSuffix(fl.Name, ".ip_gen")
}

// AppendTo appends `fl` into one of the typed file lists.
func AppendTo(systemVerilogFiles, verilogFiles, VHDLFiles, otherFiles *[]FileLib, fl FileLib) error {
	if fl.Name == "" {
		return fmt.Errorf("no file name in %+v", fl)
	}
	switch {
	case strings.HasSuffix(fl.Name, SystemVerilogExtension):
		*systemVerilogFiles = append(*systemVerilogFiles, fl)
	case strings.HasSuffix(fl.Name, VerilogExtension):
		*verilogFiles = append(*verilogFiles, fl)
	case strings.HasSuffix(fl.Name, VHDLExtension1), strings.HasSuffix(fl.Name, VHDLExtension2):
		*VHDLFiles = append(*VHDLFiles, fl)
	default:
		*otherFiles = append(*otherFiles, fl)
	}
	return nil
}

func run(args []string, stdout, stderr io.Writer) error {
	var xpr XPRBinding
	fs := flag.NewFlagSet("xprgen", flag.ContinueOnError)
	fs.SetOutput(stderr)

	// Vivado is unable to create a project in any directory other than its
	// PWD. So we need to account for that when generating.
	var dirDepth int
	fs.IntVar(&dirDepth, "dir-depth", 0, "The depth of the directory structure")

	fs.StringVar(&xpr.OutXpr, "out-xpr", "", "output XPR file")
	fs.StringVar(&xpr.SynthFileName, "out-synth", "", "output synth file")
	fs.StringVar(&xpr.PnrFileName, "out-pnr", "", "output synth file")

	fs.StringVar(&xpr.Project, "project-name", "", "the name of the top-level project")
	// Vivado requires this value, not sure if its name makes a difference.
	fs.StringVar(&xpr.Fileset, "fileset-name", "sources_1", "the name of the file set to create")
	fs.StringVar(&xpr.Top, "top-name", "", "the name of the top level entity")

	var sources RepeatedString
	fs.Var(&sources, "source", "list of source files")

	var xdcFiles RepeatedString
	fs.Var(&xdcFiles, "constraints", "lists of constraint files [.xdc]")

	var headers RepeatedString
	fs.Var(&headers, "header", "list of header files")

	var includeDirs RepeatedString
	fs.Var(&includeDirs, "include-dir", "list of include directories")

	var libraryFiles RepeatedString
	fs.Var(&libraryFiles, "library-file", "each is: library=file")
	fs.StringVar(&xpr.Part, "part", "", "The FPGA part to use for synthesis")
	fs.StringVar(&xpr.VHDLStandard, "vhdl-standard", "2008", "The VHDL language standard to use")

	fs.StringVar(&xpr.CustomFileName, "custom-filename", "", "Custom file to generate")

	var customTemplateFileName string
	fs.StringVar(&customTemplateFileName, "custom-template", "", "Custom file template")

	fs.StringVar(&xpr.LoadDcpFile, "load-dcp", "", "Input snapshot file")
	fs.StringVar(&xpr.SaveDcpFile, "save-dcp", "", "Output snapshot file")
	fs.StringVar(&xpr.BitstreamName, "bitstream", "", "Output bitstream file")
	fs.BoolVar(&xpr.PlaceholderBitstream, "placeholder-bitstream", false, "When write_bitstream fails, write a text placeholder instead of failing")
	fs.StringVar(&xpr.TimingSummaryFile, "timing-report", "", "The file to write the timing report to")
	fs.StringVar(&xpr.UtilizationFile, "utilization-report", "", "The file to write the utilization report to")
	fs.StringVar(&xpr.DRCFile, "drc-report", "", "The file to write the desitn rule check report to")
	fs.StringVar(&xpr.ProbesFile, "probes-file", "", "The file to write the debug probes to")

	var defines RepeatedString
	fs.Var(&defines, "define", "list of (System)Verilog defines")

	var generics RepeatedString
	fs.Var(&generics, "generic", "a VHDL generic in KEY=VALUE format")

	fs.StringVar(&xpr.PlaceDesignOptions, "place-design-options", "", "Options to append to place_design")
	var postPlaceDesign RepeatedString
	fs.Var(&postPlaceDesign, "post-place-design", "Commands to run after place_design")
	fs.StringVar(&xpr.RouteDesignOptions, "route-design-options", "", "Options to append to route_design")
	var postRouteDesign RepeatedString
	fs.Var(&postRouteDesign, "post-route-design", "Commands to run after route_design")

	fs.StringVar(&xpr.SynthDesignOptions, "synth-design-options", "", "Options to append to synth_design")
	var postSynthDesign RepeatedString
	fs.Var(&postSynthDesign, "post-synth-design", "Commands to run after synth_design")

	if err := fs.Parse(args); err != nil {
		return err
	}

	// Load a custom template if specified.
	var customTemplate *template.Template

	if customTemplateFileName != "" {
		b, err := os.ReadFile(customTemplateFileName)
		if err != nil {
			return fmt.Errorf("read template %s: %w", customTemplateFileName, err)
		}
		s := string(b)
		customTemplate = template.Must(template.New("custom").Funcs(template.FuncMap{"tclword": tclWord}).Parse(s))
	}

	// Build the data model.
	pPaths := make([]string, 0, dirDepth)
	for i := 0; i < dirDepth; i++ {
		pPaths = append(pPaths, "..")
	}
	ppath := strings.Join(pPaths, "/")

	var verilogFiles, systemVerilogFiles, VHDLFiles, OtherFiles []FileLib

	for _, v := range libraryFiles.values {
		s := strings.Split(v, "=")
		if len(s) < 2 {
			return fmt.Errorf("invalid format for library-file, expected library=file, got: %v", v)
		}
		if err := AppendTo(&systemVerilogFiles, &verilogFiles, &VHDLFiles,
			&OtherFiles, FileLib{Name: s[1], Library: s[0]}); err != nil {
			return fmt.Errorf("classify %s: %w", v, err)
		}
	}

	// Sort the different program files into their own file type lists. Order
	// is significant.
	for _, v := range sources.values {
		if err := AppendTo(&systemVerilogFiles, &verilogFiles, &VHDLFiles,
			&OtherFiles, FileLib{Name: v}); err != nil {
			return fmt.Errorf("classify %s: %w", v, err)
		}
	}

	var vDirs []string
	for _, v := range includeDirs.values {
		vDirs = append(vDirs, path.Join(ppath, v))
	}
	for _, f := range headers.values {
		vDirs = append(vDirs, path.Join(ppath, path.Dir(path.Clean(f))))
	}

	pwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get PWD: %w", err)
	}

	// Fill out the values that aren't directly available in flags.
	xpr.VerilogProperties = defines.values
	xpr.SystemVerilogFiles = systemVerilogFiles
	xpr.VerilogFiles = verilogFiles
	xpr.VHDLFiles = VHDLFiles
	xpr.OtherFiles = OtherFiles
	xpr.VerilogHeaders = headers.values
	xpr.VerilogIncludeDirs = vDirs
	xpr.XDCFiles = xdcFiles.values
	xpr.PWD = pwd
	xpr.VHDLGenerics = generics.values
	xpr.PostRouteDesign = postRouteDesign.values
	xpr.PostPlaceDesign = postPlaceDesign.values
	xpr.PostSynthDesign = postSynthDesign.values

	if xpr.OutXpr != "" {
		if err := WriteFile(xpr.OutXpr, xprTpl, &xpr); err != nil {
			return fmt.Errorf("write XPR %s: %w", xpr.OutXpr, err)
		}
	}
	if xpr.SynthFileName != "" {
		if err := WriteFile(xpr.SynthFileName, syntTpl, &xpr); err != nil {
			return fmt.Errorf("write synth %s: %w", xpr.SynthFileName, err)
		}
	}
	if xpr.PnrFileName != "" {
		if err := WriteFile(xpr.PnrFileName, pnrTpl, &xpr); err != nil {
			return fmt.Errorf("write PNR %s: %w", xpr.PnrFileName, err)
		}
	}
	if xpr.CustomFileName != "" {
		if err := WriteFile(xpr.CustomFileName, customTemplate, &xpr); err != nil {
			return fmt.Errorf("write %s: %w", xpr.CustomFileName, err)
		}
	}

	return nil
}

// tclWord quotes s so that Tcl reads it back as one word with the same text.
// Braces would not do: a brace without its pair, or a backslash at the end,
// breaks them.
func tclWord(s string) string {
	if s == "" {
		return "{}"
	}
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteString(`\n`)
			continue
		case '\r':
			b.WriteString(`\r`)
			continue
		case '\t':
			b.WriteString(`\t`)
			continue
		case ' ', '"', '$', ';', '[', ']', '\\', '{', '}', '#':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func runCLI(osArgs []string, stdout, stderr io.Writer) error {
	p := path.Base(osArgs[0])
	log.SetPrefix(fmt.Sprintf("%v: ", p))

	return run(osArgs[1:], stdout, stderr)
}

func main() {
	if err := runCLI(os.Args, os.Stdout, os.Stderr); err != nil {
		log.Fatalf("ERROR: %v", err)
	}
}
