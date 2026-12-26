<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Vivado synthesis2 rule.

<a id="vivado_synthesis2"></a>

## vivado_synthesis2

<pre>
load("@rules_vivado//internal:vivado_synthesis2.bzl", "vivado_synthesis2")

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


