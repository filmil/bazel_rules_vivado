<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Vivado place and route2 rule.

<a id="vivado_place_and_route2"></a>

## vivado_place_and_route2

<pre>
load("@rules_vivado//internal:vivado_place_and_route2.bzl", "vivado_place_and_route2")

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
| <a id="vivado_place_and_route2-normalize_sources"></a>normalize_sources |  Give Vivado comment-free copies of the HDL and constraint files.<br><br>On by default. Each Verilog, SystemVerilog, VHDL, XDC and Tcl file that this rule gives Vivado first goes through a small tool that removes ordinary comments, empty lines and extra whitespace, and Vivado reads its output. (`vivado_place_and_route2` gives Vivado only its `xdcs`.) An edit that changes only those leaves this action's inputs unchanged, and Bazel takes the result from the cache instead of running Vivado again.<br><br>Comments that start with `synthesis`, `synopsys`, `pragma`, `translate_off`, `translate_on`, `rtl_synthesis` or `yosys` are kept, as are strings, character literals and escaped or extended identifiers. The copies are under this target's `<name>_normalized` directory, which mirrors the source tree. Other files, such as include files with other extensions, memory images and the files of `data`, are linked into that directory too, so that relative references from the copies still resolve. The directory is also an include directory, so that includes by a path from the workspace root resolve.<br><br>Line numbers and file names change, so Vivado's messages, and the SystemVerilog macros `` `__FILE__ `` and `` `__LINE__ ``, give those of the copy. Set this to `False` to give Vivado the files as they are, for example to read Vivado's messages against the original lines.   | Boolean | optional |  `True`  |
| <a id="vivado_place_and_route2-place_design_options"></a>place_design_options |  Additional options to pass to the `place_design` command in Vivado   | String | optional |  `""`  |
| <a id="vivado_place_and_route2-placeholder_bitstream"></a>placeholder_bitstream |  When `write_bitstream` fails, write a text placeholder as the `.bit` and succeed.<br><br>By default a failed `write_bitstream`, for example on a DRC violation or a missing IP licence, fails the build. Set this only for a target that is meant to be checked through place and route without a licence for all of its IP. The placeholder is not a bitstream, and `vivado_program_device` refuses it.   | Boolean | optional |  `False`  |
| <a id="vivado_place_and_route2-post_place_design"></a>post_place_design |  TCL commands, one per line, to add after `place_design` command in Vivado   | List of strings | optional |  `[]`  |
| <a id="vivado_place_and_route2-post_route_design"></a>post_route_design |  TCL commands, one per line, to add after `route_design` command in Vivado   | List of strings | optional |  `[]`  |
| <a id="vivado_place_and_route2-route_design_options"></a>route_design_options |  Additional options to pass to the `route_design` command in Vivado   | String | optional |  `""`  |
| <a id="vivado_place_and_route2-synthesis"></a>synthesis |  The mandatory synth2 target to use   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |
| <a id="vivado_place_and_route2-xdcs"></a>xdcs |  Constraint files   | <a href="https://bazel.build/concepts/labels">List of labels</a> | optional |  `[]`  |


