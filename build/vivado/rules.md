<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Vivado rules for Bazel.

<a id="vivado_extract"></a>

## vivado_extract

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_extract")

vivado_extract(<a href="#vivado_extract-name">name</a>, <a href="#vivado_extract-env">env</a>, <a href="#vivado_extract-files">files</a>, <a href="#vivado_extract-mount">mount</a>)
</pre>

Extracts files from the Vivado installation into Bazel outputs.

**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_extract-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_extract-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_extract-files"></a>files |  Map of output path (relative to this package) to a path in the Vivado installation (inside the container in docker mode; on the host in host mode). A path starting with '/' is treated as absolute; otherwise it is resolved relative to the Vivado install path (e.g. /opt/Xilinx/<version>/Vivado).   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | required |  |
| <a id="vivado_extract-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |


<a id="vivado_gui"></a>

## vivado_gui

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_gui")

vivado_gui(<a href="#vivado_gui-name">name</a>, <a href="#vivado_gui-env">env</a>, <a href="#vivado_gui-mount">mount</a>, <a href="#vivado_gui-script">script</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_gui-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_gui-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_gui-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_gui-script"></a>script |  Optional TCL script to run on startup.   | <a href="https://bazel.build/concepts/labels">Label</a> | optional |  `None`  |


<a id="vivado_ip"></a>

## vivado_ip

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_ip")

vivado_ip(<a href="#vivado_ip-name">name</a>, <a href="#vivado_ip-data">data</a>, <a href="#vivado_ip-config">config</a>, <a href="#vivado_ip-env">env</a>, <a href="#vivado_ip-example_design">example_design</a>, <a href="#vivado_ip-module_name">module_name</a>, <a href="#vivado_ip-mount">mount</a>, <a href="#vivado_ip-part">part</a>, <a href="#vivado_ip-vlnv">vlnv</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_ip-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_ip-data"></a>data |  Files the configuration names: a `config` value of the form `data:<name>` is replaced by the path of the file of that name here, for an IP configured from a file, as MIG is from its project file.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_ip-config"></a>config |  Configuration properties for the IP.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_ip-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_ip-example_design"></a>example_design |  Open the IP's example design as well, and keep its imported sources, the testbench and the models Vivado ships for the IP, under `<name>.ip_gen/example/imports`.   | Boolean | optional |  `False`  |
| <a id="vivado_ip-module_name"></a>module_name |  The name of the IP module. Defaults to target name.   | String | optional |  `""`  |
| <a id="vivado_ip-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_ip-part"></a>part |  The target FPGA part.   | String | required |  |
| <a id="vivado_ip-vlnv"></a>vlnv |  The VLNV of the IP.   | String | required |  |


<a id="vivado_library"></a>

## vivado_library

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_library")

vivado_library(<a href="#vivado_library-name">name</a>, <a href="#vivado_library-deps">deps</a>, <a href="#vivado_library-srcs">srcs</a>, <a href="#vivado_library-data">data</a>, <a href="#vivado_library-hdrs">hdrs</a>, <a href="#vivado_library-defines">defines</a>, <a href="#vivado_library-env">env</a>, <a href="#vivado_library-includes">includes</a>, <a href="#vivado_library-library_name">library_name</a>, <a href="#vivado_library-mount">mount</a>, <a href="#vivado_library-standard">standard</a>,
               <a href="#vivado_library-use_glbl">use_glbl</a>, <a href="#vivado_library-vhdl1993">vhdl1993</a>, <a href="#vivado_library-xvlog_args">xvlog_args</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_library-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_library-deps"></a>deps |  The list of files in this library   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_library-srcs"></a>srcs |  The list of files in this library   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_library-data"></a>data |  The list of target that should be available for compilation.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_library-hdrs"></a>hdrs |  The list of include files in this library. The directory of each is an include directory, so a generated header is found where it lies.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_library-defines"></a>defines |  The list of key-to-value mappings to apply to the compilation   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_library-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_library-includes"></a>includes |  The list of additional directories to append to the include list   | List of strings | optional |  `[]`  |
| <a id="vivado_library-library_name"></a>library_name |  An optional library name, in the case the target name can not be used for some reason.   | String | optional |  `""`  |
| <a id="vivado_library-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_library-standard"></a>standard |  Specify the language standard to use   | String | optional |  `"2008"`  |
| <a id="vivado_library-use_glbl"></a>use_glbl |  Whether to use the global glbl.v.   | Boolean | optional |  `False`  |
| <a id="vivado_library-vhdl1993"></a>vhdl1993 |  Use VHDL-1993 standard else use VHDL-2008   | Boolean | optional |  `False`  |
| <a id="vivado_library-xvlog_args"></a>xvlog_args |  Extra options for xvlog, for example `["--relax"]`, which accepts code the strict checks reject, such as a net used before its declaration. Each entry is one argument, quoted for the shell and given as is, with no `$(location)` expansion. They come after the rule's own options and defines, and before the source files. Do not use them for options the rule sets (`--work`, `--log`, `--sv`, `--lib`), nor for options that read files (`-f`, `-i`, `--sourcelibdir`): such files are not inputs of the action. Verilog and SystemVerilog libraries only: a VHDL library with xvlog_args fails.   | List of strings | optional |  `[]`  |


<a id="vivado_library_transition"></a>

## vivado_library_transition

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_library_transition")

vivado_library_transition(<a href="#vivado_library_transition-name">name</a>, <a href="#vivado_library_transition-library">library</a>, <a href="#vivado_library_transition-standard">standard</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_library_transition-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_library_transition-library"></a>library |  The library to transition.   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |
| <a id="vivado_library_transition-standard"></a>standard |  The standard to transition to.   | String | required |  |


<a id="vivado_place_and_route"></a>

## vivado_place_and_route

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_place_and_route")

vivado_place_and_route(<a href="#vivado_place_and_route-name">name</a>, <a href="#vivado_place_and_route-env">env</a>, <a href="#vivado_place_and_route-mount">mount</a>, <a href="#vivado_place_and_route-synthesis">synthesis</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_place_and_route-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_place_and_route-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_place_and_route-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_place_and_route-synthesis"></a>synthesis |  The vivado synthesis to place and route   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |


<a id="vivado_place_and_route2"></a>

## vivado_place_and_route2

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_place_and_route2")

vivado_place_and_route2(<a href="#vivado_place_and_route2-name">name</a>, <a href="#vivado_place_and_route2-env">env</a>, <a href="#vivado_place_and_route2-mount">mount</a>, <a href="#vivado_place_and_route2-normalize_sources">normalize_sources</a>, <a href="#vivado_place_and_route2-place_design_options">place_design_options</a>,
                        <a href="#vivado_place_and_route2-placeholder_bitstream">placeholder_bitstream</a>, <a href="#vivado_place_and_route2-post_place_design">post_place_design</a>, <a href="#vivado_place_and_route2-post_route_design">post_route_design</a>,
                        <a href="#vivado_place_and_route2-route_design_options">route_design_options</a>, <a href="#vivado_place_and_route2-synthesis">synthesis</a>, <a href="#vivado_place_and_route2-xdcs">xdcs</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_place_and_route2-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_place_and_route2-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_place_and_route2-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_place_and_route2-normalize_sources"></a>normalize_sources |  Give Vivado comment-free copies of the constraint files.<br><br>Off by default. When `True`, each XDC and Tcl file of `xdcs` first goes through a small tool that removes ordinary comments, empty lines and extra whitespace, and Vivado reads its output. An edit that changes only those leaves this action's inputs unchanged, and Bazel takes the result from the cache instead of running Vivado again.<br><br>The copies are under this target's `<name>_normalized` directory, which mirrors the source tree. Other files of `xdcs` are linked into that directory too, so that relative references from the copies still resolve.<br><br>Line numbers and file names change, so Vivado's messages give those of the copy. A Tcl `source` command, in a constraint file or a hook, that names another constraint file by its path from the workspace root does not find it, because only the copy is an input. Leave this `False` in that case, or to read Vivado's messages against the original lines.   | Boolean | optional |  `False`  |
| <a id="vivado_place_and_route2-place_design_options"></a>place_design_options |  Additional options to pass to the `place_design` command in Vivado   | String | optional |  `""`  |
| <a id="vivado_place_and_route2-placeholder_bitstream"></a>placeholder_bitstream |  When `write_bitstream` fails, write a text placeholder as the `.bit` and succeed.<br><br>By default a failed `write_bitstream`, for example on a DRC violation or a missing IP licence, fails the build. Set this only for a target that is meant to be checked through place and route without a licence for all of its IP. The placeholder is not a bitstream, and `vivado_program_device` refuses it.   | Boolean | optional |  `False`  |
| <a id="vivado_place_and_route2-post_place_design"></a>post_place_design |  TCL commands, one per line, to add after `place_design` command in Vivado   | List of strings | optional |  `[]`  |
| <a id="vivado_place_and_route2-post_route_design"></a>post_route_design |  TCL commands, one per line, to add after `route_design` command in Vivado   | List of strings | optional |  `[]`  |
| <a id="vivado_place_and_route2-route_design_options"></a>route_design_options |  Additional options to pass to the `route_design` command in Vivado   | String | optional |  `""`  |
| <a id="vivado_place_and_route2-synthesis"></a>synthesis |  The mandatory synth2 target to use   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |
| <a id="vivado_place_and_route2-xdcs"></a>xdcs |  Constraint files   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |


<a id="vivado_program_device"></a>

## vivado_program_device

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_program_device")

vivado_program_device(<a href="#vivado_program_device-name">name</a>, <a href="#vivado_program_device-deps">deps</a>, <a href="#vivado_program_device-data">data</a>, <a href="#vivado_program_device-prog_daemon">prog_daemon</a>, <a href="#vivado_program_device-prog_daemon_args">prog_daemon_args</a>)
</pre>

Loads a bitstream into the FPGA's volatile configuration memory.

`bazel run` the target. It connects to a hw_server and programs the
bitstream of the target in `deps`, unless `--bitfile` names another.

Flags:

- `--hostport`: the hw_server, often `localhost:3122`. Required.
- `--device`: the hardware target.
- `--bitfile`: a bitstream to program in place of the target's own, such
  as one that another session already built and checked. A relative path
  is relative to where `bazel run` was started. It is required when the
  target has no `deps`, which lets one target program bitstreams that
  were built elsewhere, without running place and route. A target with
  `deps` still builds its own bitstream when it is run, `--bitfile` or
  not, since that bitstream is among its runfiles.
- `--sha256`: the SHA-256 that the bitstream must have, in hex. When the
  file's differs, the device is not programmed. It checks the `--bitfile`
  file when there is one, and the target's own bitstream otherwise.

The script refuses a file that does not start as a Xilinx `.bit` file
does, such as the placeholder that `vivado_place_and_route2` writes for a
failed `write_bitstream`.

**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_program_device-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_program_device-deps"></a>deps |  The target whose bitstream to program. Give one: of several, only the last is used. Without one, `--bitfile` is required when the target is run.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_program_device-data"></a>data |  The list of dependencies to expand   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_program_device-prog_daemon"></a>prog_daemon |  The binary to start before programming   | <a href="https://bazel.build/concepts/labels">Label</a> | optional |  `None`  |
| <a id="vivado_program_device-prog_daemon_args"></a>prog_daemon_args |  The args to give to prog_daemon, subject to make var substitution   | List of strings | optional |  `[]`  |


<a id="vivado_program_flash"></a>

## vivado_program_flash

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_program_flash")

vivado_program_flash(<a href="#vivado_program_flash-name">name</a>, <a href="#vivado_program_flash-deps">deps</a>, <a href="#vivado_program_flash-data">data</a>, <a href="#vivado_program_flash-flash_part">flash_part</a>, <a href="#vivado_program_flash-format">format</a>, <a href="#vivado_program_flash-interface">interface</a>, <a href="#vivado_program_flash-loaddata">loaddata</a>, <a href="#vivado_program_flash-prog_daemon">prog_daemon</a>,
                     <a href="#vivado_program_flash-prog_daemon_args">prog_daemon_args</a>, <a href="#vivado_program_flash-size">size</a>)
</pre>

Programs a bitstream into a device's non-volatile configuration flash (SPI/QSPI) so it loads automatically on power-up. `bazel build` produces the flash image (.mcs/.bin); `bazel run` writes it to the board (requires --hostport and --device).

**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_program_flash-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_program_flash-deps"></a>deps |  Exactly one target providing the bitstream to flash.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_program_flash-data"></a>data |  The list of dependencies to expand in prog_daemon_args.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_program_flash-flash_part"></a>flash_part |  The Vivado cfgmem part name of the target flash device, e.g. 'mt25ql256-spi-x1_x2_x4'. Board-specific; see `get_cfgmem_parts` in Vivado.   | String | required |  |
| <a id="vivado_program_flash-format"></a>format |  The flash image format produced by `write_cfgmem`.   | String | optional |  `"mcs"`  |
| <a id="vivado_program_flash-interface"></a>interface |  The flash programming interface, e.g. SPIx1/SPIx2/SPIx4.   | String | optional |  `"SPIx4"`  |
| <a id="vivado_program_flash-loaddata"></a>loaddata |  Files to place in the flash image beside the bitstream, each keyed to its start address in hex, e.g. `{"//sw:program_bin": "0x00A00000"}`. Passed to `write_cfgmem -loaddata`. Each must be exactly one file, and the address must lie past the end of the bitstream.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: Label -> String</a> | optional |  `{}`  |
| <a id="vivado_program_flash-prog_daemon"></a>prog_daemon |  Optional binary to start before programming (e.g. a hardware server).   | <a href="https://bazel.build/concepts/labels">Label</a> | optional |  `None`  |
| <a id="vivado_program_flash-prog_daemon_args"></a>prog_daemon_args |  Args for prog_daemon, subject to make var substitution.   | List of strings | optional |  `[]`  |
| <a id="vivado_program_flash-size"></a>size |  The flash capacity in megabytes (MB), passed to `write_cfgmem -size`.   | Integer | required |  |


<a id="vivado_project"></a>

## vivado_project

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_project")

vivado_project(<a href="#vivado_project-name">name</a>, <a href="#vivado_project-deps">deps</a>, <a href="#vivado_project-srcs">srcs</a>, <a href="#vivado_project-hdrs">hdrs</a>, <a href="#vivado_project-defines">defines</a>, <a href="#vivado_project-env">env</a>, <a href="#vivado_project-include_dirs">include_dirs</a>, <a href="#vivado_project-mount">mount</a>, <a href="#vivado_project-part">part</a>, <a href="#vivado_project-top_level">top_level</a>, <a href="#vivado_project-xdcs">xdcs</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_project-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_project-deps"></a>deps |  The list of library dependencies   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_project-srcs"></a>srcs |  A list of source files.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_project-hdrs"></a>hdrs |  A list of header files.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_project-defines"></a>defines |  A list of defines.   | List of strings | optional |  `[]`  |
| <a id="vivado_project-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_project-include_dirs"></a>include_dirs |  A list of include directories.   | List of strings | optional |  `[]`  |
| <a id="vivado_project-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_project-part"></a>part |  The part that is targeted by this project   | String | required |  |
| <a id="vivado_project-top_level"></a>top_level |  Top level entity name   | String | required |  |
| <a id="vivado_project-xdcs"></a>xdcs |  A list of constraints files to use.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |


<a id="vivado_read_ila"></a>

## vivado_read_ila

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_read_ila")

vivado_read_ila(<a href="#vivado_read_ila-name">name</a>, <a href="#vivado_read_ila-deps">deps</a>)
</pre>

Captures an ILA core's data into a VCD file.

`bazel run` the target. It connects to a hw_server, loads the probes of
the bitstream in `deps`, runs the ILA core and writes what it captured.

Flags:

- `--hostport`: the hw_server, often `localhost:3122`. Required.
- `--device`: the hardware target.
- `--trigger=probe=value`: compare one probe against a value, for
  example `--trigger=state=eq3'h5`. Repeat it to trigger on several
  probes; probes not named stay don't-care. A bare value, such as
  `--trigger=eq1'b1`, sets every probe, which only works when all the
  probes have the same width.
- `--trigger_file`: a file of `probe value` lines, with `#` comments,
  read before the `--trigger` flags. A relative path is relative to
  where `bazel run` was started.
- `--trigger_position`: the sample of the window at which the trigger
  lands (`CONTROL.TRIGGER_POSITION`).
- `--window_count`: the number of windows the capture depth is split
  into (`CONTROL.WINDOW_COUNT`).
- `--vcd`: the output file, `ila_data.vcd` by default.

A probe may be named with or without its bus range: `addr` and
`addr[34:0]` are the same probe. A name that matches no probe stops the
run and lists the probes of the core.

**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_read_ila-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_read_ila-deps"></a>deps |  The list of deps containing bitstream/probes code   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |


<a id="vivado_repl"></a>

## vivado_repl

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_repl")

vivado_repl(<a href="#vivado_repl-name">name</a>, <a href="#vivado_repl-data">data</a>, <a href="#vivado_repl-env">env</a>, <a href="#vivado_repl-mount">mount</a>, <a href="#vivado_repl-script">script</a>, <a href="#vivado_repl-use_terminal">use_terminal</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_repl-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_repl-data"></a>data |  Files (or targets whose default outputs and runfiles) to make available in the REPL's working directory inside the container.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_repl-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_repl-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_repl-script"></a>script |  Optional TCL script to run on startup.   | <a href="https://bazel.build/concepts/labels">Label</a> | optional |  `None`  |
| <a id="vivado_repl-use_terminal"></a>use_terminal |  If true (default), run the container with `-it` so Vivado gets an interactive TTY. Set to false for non-interactive contexts (e.g. piped input or CI), where `-it` would fail with 'the input device is not a TTY'.   | Boolean | optional |  `True`  |


<a id="vivado_report"></a>

## vivado_report

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_report")

vivado_report(<a href="#vivado_report-name">name</a>, <a href="#vivado_report-data">data</a>, <a href="#vivado_report-outs">outs</a>, <a href="#vivado_report-checkpoint">checkpoint</a>, <a href="#vivado_report-env">env</a>, <a href="#vivado_report-mount">mount</a>, <a href="#vivado_report-tcl">tcl</a>, <a href="#vivado_report-xdcs">xdcs</a>)
</pre>

Runs a TCL report script on the checkpoint of a synthesis, or of a place and route.

The standard reports of `vivado_synthesis2` answer some questions. For any
other one, such as the worst paths through a given net, the only hook is
`post_synth_design`, and a change there runs the whole synthesis again.
This rule is an action of its own: it opens the checkpoint that the
synthesis wrote, reads `xdcs` if any, and sources `tcl`. A change of the
script runs this action again, and the synthesis stays cached.

`checkpoint` may be a `vivado_place_and_route2` target as well. The script
then finds the routed design, as it was after the commands in the
`post_route_design` attribute of that target, and can report what is known
only after routing, such as the timing with the real net delays. The place
and route stays cached in the same way.

```python
# fpga/timing/BUILD.bazel
vivado_report(
    name = "paths",
    checkpoint = ":core_synth",
    data = ["blocks.tcl"],
    tcl = "paths.tcl",
    outs = [
        "paths.rpt",
        "summary.rpt",
    ],
)
```

Vivado runs in the execution root, as in the other rules, so the script
does not write its files by a bare name. It finds two TCL arrays:

* `report_out` has the path of each file of `outs`, by its name in `outs`.
* `report_data` has the path of each file of `data`, by its path in the
  workspace, such as `fpga/timing/blocks.tcl`. That is the `short_path` of
  the file, so a file of another repository has `../<repository>/` in front.

```tcl
source $::report_data(fpga/timing/blocks.tcl)
report_timing -max_paths 10 -file $::report_out(paths.rpt)
report_timing_summary -file $::report_out(summary.rpt)
```

The rule does not create or truncate the files of `outs`: the script may
write one file with several commands, such as `report_timing -append`.
The run fails if the script fails, and if the script ends without one of
the files of `outs`; the script may change the directory. The checkpoint
is read and never written.

The checkpoint has the constraints that the synthesis applied, such as
the clocks, and the one of a place and route has the `xdcs` of that step
too. `xdcs` is for constraints that the checkpoint lacks. A file that is
in the checkpoint and is listed here again is read a second time, and
Vivado then defines its clocks again. The constraints of `xdcs` are for
the reports alone: the rule runs no placement and no routing after them,
and the checkpoint is not written.

Besides `outs`, the target has the log of the run, `<name>.log`. The
output group `tcl` has the script that Vivado runs, `<name>.report.tcl`.

**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_report-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_report-data"></a>data |  Other files that the script reads, such as a TCL file that it sources. The script finds the path of each in the TCL array `report_data`, by its path in the workspace   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_report-outs"></a>outs |  The files that the script writes. The script finds the path of each in the TCL array `report_out`, by the name given here   | List of labels; <a href="https://bazel.build/reference/be/common-definitions#configurable-attributes">nonconfigurable</a> | required |  |
| <a id="vivado_report-checkpoint"></a>checkpoint |  The `vivado_synthesis2` or `vivado_place_and_route2` target whose checkpoint is opened   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |
| <a id="vivado_report-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_report-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_report-tcl"></a>tcl |  The TCL report script, sourced after the checkpoint is open and `xdcs` are read   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |
| <a id="vivado_report-xdcs"></a>xdcs |  Constraint files that the checkpoint lacks, read in this order after the checkpoint is open. The checkpoint has the constraints of the step that wrote it, and of the steps before; do not list those again   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |


<a id="vivado_simulation"></a>

## vivado_simulation

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_simulation")

vivado_simulation(<a href="#vivado_simulation-name">name</a>, <a href="#vivado_simulation-data">data</a>, <a href="#vivado_simulation-args">args</a>, <a href="#vivado_simulation-config">config</a>, <a href="#vivado_simulation-custom_tcl_script">custom_tcl_script</a>, <a href="#vivado_simulation-defines">defines</a>, <a href="#vivado_simulation-env">env</a>, <a href="#vivado_simulation-extra_modules">extra_modules</a>,
                  <a href="#vivado_simulation-generic_tops">generic_tops</a>, <a href="#vivado_simulation-library">library</a>, <a href="#vivado_simulation-mount">mount</a>, <a href="#vivado_simulation-template">template</a>, <a href="#vivado_simulation-top">top</a>, <a href="#vivado_simulation-xelab_args">xelab_args</a>, <a href="#vivado_simulation-xelab_relaxed">xelab_relaxed</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_simulation-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_simulation-data"></a>data |  A list of data targets.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_simulation-args"></a>args |  Custom args to xsim   | List of strings | optional |  `[]`  |
| <a id="vivado_simulation-config"></a>config |  If specified, the said named configuration will be selected (VHDL)   | String | optional |  `""`  |
| <a id="vivado_simulation-custom_tcl_script"></a>custom_tcl_script |  Custom TCL script to run simulation with   | <a href="https://bazel.build/concepts/labels">Label</a> | optional |  `None`  |
| <a id="vivado_simulation-defines"></a>defines |  The list of key-to-value mappings to apply to the compilation   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_simulation-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_simulation-extra_modules"></a>extra_modules |  Names of additional modules to co-simulate   | List of strings | optional |  `[]`  |
| <a id="vivado_simulation-generic_tops"></a>generic_tops |  The list of key-to-value mappings to apply to the compilation   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_simulation-library"></a>library |  The library to run the simulation from   | <a href="https://bazel.build/concepts/labels">Label</a> | optional |  `None`  |
| <a id="vivado_simulation-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_simulation-template"></a>template |  The TCL template to run.   | <a href="https://bazel.build/concepts/labels">Label</a> | optional |  `"@rules_vivado//build/vivado:xsim.tcl.template"`  |
| <a id="vivado_simulation-top"></a>top |  Name of the top level entity to simulate   | String | optional |  `""`  |
| <a id="vivado_simulation-xelab_args"></a>xelab_args |  Custom args to elaboration step   | List of strings | optional |  `[]`  |
| <a id="vivado_simulation-xelab_relaxed"></a>xelab_relaxed |  Relax HDL checks, sometimes needed for Verilog modules   | Boolean | optional |  `False`  |


<a id="vivado_synthesis"></a>

## vivado_synthesis

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_synthesis")

vivado_synthesis(<a href="#vivado_synthesis-name">name</a>, <a href="#vivado_synthesis-env">env</a>, <a href="#vivado_synthesis-mount">mount</a>, <a href="#vivado_synthesis-project">project</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_synthesis-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_synthesis-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_synthesis-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_synthesis-project"></a>project |  The Vivado project to work on   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |


<a id="vivado_synthesis2"></a>

## vivado_synthesis2

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_synthesis2")

vivado_synthesis2(<a href="#vivado_synthesis2-name">name</a>, <a href="#vivado_synthesis2-deps">deps</a>, <a href="#vivado_synthesis2-srcs">srcs</a>, <a href="#vivado_synthesis2-data">data</a>, <a href="#vivado_synthesis2-hdrs">hdrs</a>, <a href="#vivado_synthesis2-defines">defines</a>, <a href="#vivado_synthesis2-env">env</a>, <a href="#vivado_synthesis2-generics">generics</a>, <a href="#vivado_synthesis2-include_dirs">include_dirs</a>, <a href="#vivado_synthesis2-mount">mount</a>,
                  <a href="#vivado_synthesis2-normalize_sources">normalize_sources</a>, <a href="#vivado_synthesis2-part">part</a>, <a href="#vivado_synthesis2-post_synth_design">post_synth_design</a>, <a href="#vivado_synthesis2-synth_design_options">synth_design_options</a>, <a href="#vivado_synthesis2-top">top</a>, <a href="#vivado_synthesis2-xdcs">xdcs</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_synthesis2-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_synthesis2-deps"></a>deps |  The sources for the libraries   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_synthesis2-srcs"></a>srcs |  The sources for the `work` library   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_synthesis2-data"></a>data |  Other data   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_synthesis2-hdrs"></a>hdrs |  The headers for the `work` library if verilog   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_synthesis2-defines"></a>defines |  Verilog defines, from name to value. Each one is given to `synth_design` as a `-verilog_define`. A value may have spaces and quotes. Two kinds of values gave errors in Vivado 2025.2, which had received them intact: a string with a backslash, where Vivado drops one level of backslashes, and the string `"{"`, which worked as the only define but failed among several.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_synthesis2-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_synthesis2-generics"></a>generics |  A dictionary of generics.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_synthesis2-include_dirs"></a>include_dirs |  A list of include directories.   | List of strings | optional |  `[]`  |
| <a id="vivado_synthesis2-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_synthesis2-normalize_sources"></a>normalize_sources |  Give Vivado comment-free copies of the HDL and constraint files.<br><br>Off by default. When `True`, each Verilog, SystemVerilog, VHDL, XDC and Tcl file of `srcs`, `hdrs`, `deps` and `xdcs` first goes through a small tool that removes ordinary comments, empty lines and extra whitespace, and Vivado reads its output. An edit that changes only those leaves this action's inputs unchanged, and Bazel takes the result from the cache instead of running Vivado again.<br><br>Comments that start with `synthesis`, `synopsys`, `pragma`, `translate_off`, `translate_on`, `rtl_synthesis` or `yosys` are kept, as are strings, character literals and escaped or extended identifiers. The copies are under this target's `<name>_normalized` directory, which mirrors the source tree. Other files, such as include files with other extensions, memory images and the files of `data`, are linked into that directory too, so that relative references from the copies still resolve. The directory is also an include directory, after those of `include_dirs`, so that includes by a path from the workspace root resolve.<br><br>Line numbers and file names change, so Vivado's messages, and the SystemVerilog macros `` `__FILE__ `` and `` `__LINE__ ``, give those of the copy. A Tcl `source` command, in a constraint file or a hook, that names another constraint file by its path from the workspace root does not find it, because only the copy is an input. Leave this `False` in that case, or to read Vivado's messages against the original lines.   | Boolean | optional |  `False`  |
| <a id="vivado_synthesis2-part"></a>part |  The part that is targeted by this project   | String | required |  |
| <a id="vivado_synthesis2-post_synth_design"></a>post_synth_design |  TCL commands, one per line, to add after `synth_design` command in Vivado   | List of strings | optional |  `[]`  |
| <a id="vivado_synthesis2-synth_design_options"></a>synth_design_options |  Additional options to pass to the `synth_design` command in Vivado   | String | optional |  `""`  |
| <a id="vivado_synthesis2-top"></a>top |  Mandatory name of the top level entity   | String | required |  |
| <a id="vivado_synthesis2-xdcs"></a>xdcs |  Constraint files   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |


<a id="vivado_test"></a>

## vivado_test

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_test")

vivado_test(<a href="#vivado_test-name">name</a>, <a href="#vivado_test-data">data</a>, <a href="#vivado_test-config">config</a>, <a href="#vivado_test-custom_tcl_script">custom_tcl_script</a>, <a href="#vivado_test-defines">defines</a>, <a href="#vivado_test-env">env</a>, <a href="#vivado_test-extra_modules">extra_modules</a>, <a href="#vivado_test-generic_tops">generic_tops</a>,
            <a href="#vivado_test-library">library</a>, <a href="#vivado_test-mount">mount</a>, <a href="#vivado_test-template">template</a>, <a href="#vivado_test-top">top</a>, <a href="#vivado_test-xelab_args">xelab_args</a>, <a href="#vivado_test-xelab_relaxed">xelab_relaxed</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_test-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_test-data"></a>data |  A list of data targets.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_test-config"></a>config |  If specified, the said named configuration will be selected (VHDL)   | String | optional |  `""`  |
| <a id="vivado_test-custom_tcl_script"></a>custom_tcl_script |  Custom TCL script to run simulation with   | <a href="https://bazel.build/concepts/labels">Label</a> | optional |  `None`  |
| <a id="vivado_test-defines"></a>defines |  The list of key-to-value mappings to apply to the compilation   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_test-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_test-extra_modules"></a>extra_modules |  Names of additional modules to co-simulate   | List of strings | optional |  `[]`  |
| <a id="vivado_test-generic_tops"></a>generic_tops |  The list of key-to-value mappings to apply to the compilation   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_test-library"></a>library |  The library to run the simulation from   | <a href="https://bazel.build/concepts/labels">Label</a> | optional |  `None`  |
| <a id="vivado_test-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_test-template"></a>template |  The TCL template to run.   | <a href="https://bazel.build/concepts/labels">Label</a> | optional |  `"@rules_vivado//build/vivado:xsim.tcl.template"`  |
| <a id="vivado_test-top"></a>top |  Name of the top level entity to simulate   | String | optional |  `""`  |
| <a id="vivado_test-xelab_args"></a>xelab_args |  Custom args to elaboration step   | List of strings | optional |  `[]`  |
| <a id="vivado_test-xelab_relaxed"></a>xelab_relaxed |  Relax HDL checks, sometimes needed for Verilog modules   | Boolean | optional |  `False`  |


<a id="vivado_toolchain"></a>

## vivado_toolchain

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_toolchain")

vivado_toolchain(<a href="#vivado_toolchain-name">name</a>, <a href="#vivado_toolchain-container">container</a>, <a href="#vivado_toolchain-mode">mode</a>, <a href="#vivado_toolchain-runner">runner</a>, <a href="#vivado_toolchain-vivado_path">vivado_path</a>, <a href="#vivado_toolchain-vivado_version">vivado_version</a>)
</pre>

Declares a Vivado execution toolchain.

The built-in instances live in `//toolchains`. Declare your own instance (and
register it with a `toolchain()` wrapper) to customize how Vivado is invoked,
e.g. to point at a nonstandard host installation:

```python
vivado_toolchain(
    name = "my_host_vivado",
    mode = "host",
    vivado_path = "/tools/Xilinx/Vivado/2024.2",
    vivado_version = "2024.2",
    runner = "@rules_vivado//internal:host_run",
)
```

**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_toolchain-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_toolchain-container"></a>container |  The Vivado Docker image (docker mode only). Empty means derived from the version as `xilinx-vivado:<version>`, unless overridden by the --//internal:vivado_container flag.   | String | optional |  `""`  |
| <a id="vivado_toolchain-mode"></a>mode |  How Vivado is executed: in the Docker container, or directly on the host.   | String | required |  |
| <a id="vivado_toolchain-runner"></a>runner |  The runner executable that command lines are prefixed with: `@rules_bid//build:docker_run` for docker mode, `//internal:host_run` for host mode. Both accept the same command line flags.   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |
| <a id="vivado_toolchain-vivado_path"></a>vivado_path |  The Vivado install path (inside the container in docker mode; on the host filesystem in host mode). Empty means derived from the version as `/opt/Xilinx/<version>/Vivado`, unless overridden by the --//internal:vivado_path flag.   | String | optional |  `""`  |
| <a id="vivado_toolchain-vivado_version"></a>vivado_version |  The Vivado version. Empty means the built-in default, unless overridden by the --//internal:vivado_version flag.   | String | optional |  `""`  |


<a id="vivado_unisims_library"></a>

## vivado_unisims_library

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_unisims_library")

vivado_unisims_library(<a href="#vivado_unisims_library-name">name</a>, <a href="#vivado_unisims_library-env">env</a>, <a href="#vivado_unisims_library-export_libraries">export_libraries</a>, <a href="#vivado_unisims_library-family">family</a>, <a href="#vivado_unisims_library-force">force</a>, <a href="#vivado_unisims_library-language">language</a>, <a href="#vivado_unisims_library-libraries">libraries</a>, <a href="#vivado_unisims_library-mount">mount</a>,
                       <a href="#vivado_unisims_library-no_ip_compile">no_ip_compile</a>, <a href="#vivado_unisims_library-no_systemc_compile">no_systemc_compile</a>, <a href="#vivado_unisims_library-quiet">quiet</a>, <a href="#vivado_unisims_library-simulator">simulator</a>, <a href="#vivado_unisims_library-skip_libraries">skip_libraries</a>, <a href="#vivado_unisims_library-template">template</a>,
                       <a href="#vivado_unisims_library-verbose">verbose</a>)
</pre>



**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_unisims_library-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_unisims_library-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_unisims_library-export_libraries"></a>export_libraries |  The libraries to make available to users.   | List of strings | optional |  `["unisim", "unimacro", "unifast"]`  |
| <a id="vivado_unisims_library-family"></a>family |  The device family to compile the library for.   | String | optional |  `"artix7"`  |
| <a id="vivado_unisims_library-force"></a>force |  Whether to force compilation.   | Boolean | optional |  `False`  |
| <a id="vivado_unisims_library-language"></a>language |  The language to compile for: vhdl\|verilog\|all   | String | optional |  `"vhdl"`  |
| <a id="vivado_unisims_library-libraries"></a>libraries |  The libraries to compile: unisim\|simprim\|...\|all   | List of strings | optional |  `["unisim"]`  |
| <a id="vivado_unisims_library-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_unisims_library-no_ip_compile"></a>no_ip_compile |  Whether to skip IP compile.   | Boolean | optional |  `False`  |
| <a id="vivado_unisims_library-no_systemc_compile"></a>no_systemc_compile |  Whether to skip SystemC compile.   | Boolean | optional |  `False`  |
| <a id="vivado_unisims_library-quiet"></a>quiet |  Whether to be quiet.   | Boolean | optional |  `False`  |
| <a id="vivado_unisims_library-simulator"></a>simulator |  Name of the top level entity to simulate   | String | optional |  `"xsim"`  |
| <a id="vivado_unisims_library-skip_libraries"></a>skip_libraries |  The list of libraries to skip.   | List of strings | optional |  `[]`  |
| <a id="vivado_unisims_library-template"></a>template |  The template for the compile_simlib script.   | <a href="https://bazel.build/concepts/labels">Label</a> | optional |  `"@rules_vivado//build/vivado:compile_simlib.tcl.template"`  |
| <a id="vivado_unisims_library-verbose"></a>verbose |  Whether to be verbose.   | Boolean | optional |  `False`  |


<a id="vivado_view"></a>

## vivado_view

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_view")

vivado_view(<a href="#vivado_view-name">name</a>, <a href="#vivado_view-data">data</a>, <a href="#vivado_view-dep">dep</a>, <a href="#vivado_view-env">env</a>, <a href="#vivado_view-mount">mount</a>)
</pre>

Opens a Vivado simulator GUI (xsim) for a generated waveform database (wdb) file.

Example:
```bzl
load("@bazel_rules_vivado//build/vivado:rules.bzl", "vivado_simulation", "vivado_view")

vivado_simulation(
    name = "my_simulation",
    top = "my_top_module",
    # ...
)

vivado_view(
    name = "my_simulation_view",
    dep = ":my_simulation",
    data = ["//path/to/my:custom_waveform_config.wcfg"],
)
```

**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="vivado_view-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="vivado_view-data"></a>data |  A list of data targets to pass into the sandbox.   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |
| <a id="vivado_view-dep"></a>dep |  The dependency that generates the wdb file (e.g. vivado_simulation).   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |
| <a id="vivado_view-env"></a>env |  A dictionary of env variables to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="vivado_view-mount"></a>mount |  A dictionary of mounts to define for the run.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |


<a id="vivado_config"></a>

## vivado_config

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_config")

vivado_config(<a href="#vivado_config-ctx">ctx</a>)
</pre>

Resolves the Vivado configuration from the Vivado toolchain.

**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="vivado_config-ctx"></a>ctx |  The rule context. The rule must declare `toolchains = [VIVADO_TOOLCHAIN_TYPE]`.   |  none |

**RETURNS**

A struct with fields:
  mode: "docker" or "host".
  is_host: convenience bool, True in host mode.
  vivado_version: the Vivado version string.
  container: the Docker image (meaningful in docker mode only).
  vivado_path: the Vivado install path.
  runner: the runner executable, as a FilesToRunProvider. Pass it in
    `tools = [...]` of actions that run Vivado, and start their
    command line with `runner.executable.path`: docker-mode flags
    first, then the Vivado command (see docs/vivado-toolchain.md).
  runner_default_runfiles: the runner's default runfiles, for rules
    that place the runner into runfiles of generated scripts.


<a id="vivado_generics"></a>

## vivado_generics

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_generics")

vivado_generics(<a href="#vivado_generics-name">name</a>, <a href="#vivado_generics-verilog_top">verilog_top</a>, <a href="#vivado_generics-vhdl_top">vhdl_top</a>, <a href="#vivado_generics-params">params</a>, <a href="#vivado_generics-generics">generics</a>, <a href="#vivado_generics-data">data</a>, <a href="#vivado_generics-synth">synth</a>)
</pre>

Generates TCL scripts for generics/parameters.

**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="vivado_generics-name"></a>name |  Target name.   |  none |
| <a id="vivado_generics-verilog_top"></a>verilog_top |  Verilog top entity.   |  `None` |
| <a id="vivado_generics-vhdl_top"></a>vhdl_top |  VHDL top entity.   |  `None` |
| <a id="vivado_generics-params"></a>params |  Dictionary of parameters.   |  `{}` |
| <a id="vivado_generics-generics"></a>generics |  Dictionary of generics.   |  `{}` |
| <a id="vivado_generics-data"></a>data |  Data targets.   |  `None` |
| <a id="vivado_generics-synth"></a>synth |  Synthesis target.   |  `None` |


<a id="vivado_ila"></a>

## vivado_ila

<pre>
load("@rules_vivado//build/vivado:rules.bzl", "vivado_ila")

vivado_ila(<a href="#vivado_ila-name">name</a>, <a href="#vivado_ila-part">part</a>, <a href="#vivado_ila-probe_widths">probe_widths</a>, <a href="#vivado_ila-data_depth">data_depth</a>, <a href="#vivado_ila-enable_storage_qualification">enable_storage_qualification</a>, <a href="#vivado_ila-input_pipe_stages">input_pipe_stages</a>,
           <a href="#vivado_ila-enable_trigger_out">enable_trigger_out</a>, <a href="#vivado_ila-enable_trigger_in">enable_trigger_in</a>, <a href="#vivado_ila-ila_version">ila_version</a>, <a href="#vivado_ila-kwargs">**kwargs</a>)
</pre>

Generates an Integrated Logic Analyzer (ILA) IP core using the vivado_ip rule.

**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="vivado_ila-name"></a>name |  A unique name for this target.   |  none |
| <a id="vivado_ila-part"></a>part |  The target FPGA part (e.g. "xc7a200tsbg484-1").   |  none |
| <a id="vivado_ila-probe_widths"></a>probe_widths |  List of integers representing the width of each probe. For example: [1, 8, 32] creates 3 probes (PROBE0 width 1, PROBE1 width 8, PROBE2 width 32).   |  none |
| <a id="vivado_ila-data_depth"></a>data_depth |  The sample data depth. Options: 1024, 2048, 4096, 8192, 16384, 32768, 65536, 131072.   |  `1024` |
| <a id="vivado_ila-enable_storage_qualification"></a>enable_storage_qualification |  Enable storage qualification (capturing only when a trigger condition is met).   |  `False` |
| <a id="vivado_ila-input_pipe_stages"></a>input_pipe_stages |  Number of input pipeline stages to improve timing closure.   |  `0` |
| <a id="vivado_ila-enable_trigger_out"></a>enable_trigger_out |  Enable trigger output port.   |  `False` |
| <a id="vivado_ila-enable_trigger_in"></a>enable_trigger_in |  Enable trigger input port.   |  `False` |
| <a id="vivado_ila-ila_version"></a>ila_version |  The version of the ILA IP core. Default is "6.2".   |  `"6.2"` |
| <a id="vivado_ila-kwargs"></a>kwargs |  Additional arguments to pass to the underlying vivado_ip target.   |  none |


