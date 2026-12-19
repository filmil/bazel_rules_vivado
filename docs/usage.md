# Usage

## Running Vivado REPL

You can start a Vivado TCL REPL session using Bazel:

```bash
bazel run //build/vivado:repl
```

This will start Vivado in TCL mode within the container, mounting your current workspace.

You can also pass a custom TCL script to be executed upon startup using the `script` attribute:

```python
vivado_repl(
    name = "repl_with_script",
    script = "my_script.tcl",
)
```

## Running Vivado GUI

You can start the Vivado GUI using Bazel:

```bash
bazel run //build/vivado:gui
```

This requires an X11 server running on your host and will forward the X11 socket to the container.

Similarly to the REPL, you can pass a custom TCL script to be executed upon startup:

```python
vivado_gui(
    name = "gui_with_script",
    script = "my_script.tcl",
)
```

## Generating Custom AMD IP

You can generate and configure custom AMD IP blocks and use them as libraries:

```python
vivado_ip(
    name = "clk_wiz_0",
    vlnv = "xilinx.com:ip:clk_wiz:6.0",
    part = "xc7a200tfbg484-2",
    config = {
        "PRIM_SOURCE": "Single_ended_clock_capable_pin",
        "CLKOUT1_REQUESTED_OUT_FREQ": "100.000",
    },
)

# Then use clk_wiz_0 as a dependency in other rules
vivado_simulation(
    name = "sim",
    library = ":my_lib",
    deps = [":clk_wiz_0"],
    top = "tb",
)
```

A configuration Vivado rejects fails the build. Vivado leaves with a
clean exit status whether or not its script got where it was going, so
the generation script checks each step itself, and the action reads the
log as well; the error Vivado printed is shown. The out-of-context
synthesis the script attempts after the sources are generated is best
effort, and its errors do not fail the build: what the rule delivers is
the IP's sources.

`//ip/custom_ip:clk_wiz_rejected` in the integration workspace is such a
configuration, kept so that the failure can be seen.

An IP that ships an example design can keep it beside its sources:
`example_design = True` opens the example project as well and copies
what it imports, the testbench and the models Vivado writes for the
IP, to `<name>.ip_gen/example/imports`. A `genrule` over the rule's
output picks the files a simulation needs, and a `vivado_library` lists
the headers among them in `hdrs`, whose directories are include
directories, so the model's own `include`s resolve. The PCIe example
design, say, holds a behavioural root port and the host that drives
it, which is what a test of an endpoint needs on the other end of the
link.

An IP configured from a file rather than from properties, MIG from its
project file say, names the file in `config` as `data:<name>` and lists
it in `data`; the rule copies it into the IP's own directory before the
configuration is set, which is where such an IP reads it from.


<a id="reports-on-a-synthesis-checkpoint"></a>

## Reports on a checkpoint

`vivado_report` runs a TCL script of yours on the checkpoint that a
`vivado_synthesis2` target wrote, and keeps the files the script writes:

```python
vivado_synthesis2(
    name = "synth",
    srcs = [":srcs"],
    part = "xc7a200tfbg484-2",
    top = "test",
)

vivado_report(
    name = "timing",
    outs = [
        "timing_paths.rpt",
        "timing_summary.rpt",
    ],
    checkpoint = ":synth",
    tcl = "timing.tcl",
)
```

The report is an action of its own. A change of `timing.tcl` runs Vivado
for the reports only, and the synthesis comes from the cache; the same
commands in `post_synth_design` would run the synthesis again.

Vivado runs in the execution root, so the script takes the path of each
file from a TCL array: `report_out` for the files of `outs`, by the name
in `outs`, and `report_data` for the files of `data`, by their path in the
workspace.

```tcl
# timing.tcl
report_timing_summary -file $::report_out(timing_summary.rpt)
report_timing -max_paths 10 -file $::report_out(timing_paths.rpt)
```

The checkpoint has the constraints of the synthesis already, so `xdcs`
is only for constraints that it lacks.

The build fails if the script fails, or ends without one of the files of
`outs`. `//ip/generics:timing` in the integration workspace is this
example.

`checkpoint` takes a `vivado_place_and_route2` target too. The script then
finds the routed design, and reports what is known only after routing:

```python
vivado_place_and_route2(
    name = "pnr",
    synthesis = ":synth",
)

vivado_report(
    name = "timing_routed",
    outs = [
        "route_status.rpt",
        "timing_routed_summary.rpt",
    ],
    checkpoint = ":pnr",
    tcl = "timing_routed.tcl",
)
```

```tcl
# timing_routed.tcl
report_route_status -file $::report_out(route_status.rpt)
report_timing_summary -file $::report_out(timing_routed_summary.rpt)
```

A change of `timing_routed.tcl` runs Vivado for these reports only, and
the place and route comes from the cache. `//ip/generics:timing_routed`
in the integration workspace is this example.
