<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Vivado report rule.

<a id="vivado_report"></a>

## vivado_report

<pre>
load("@rules_vivado//internal:vivado_report.bzl", "vivado_report")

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


