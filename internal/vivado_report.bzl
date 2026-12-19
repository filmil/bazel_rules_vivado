"""Vivado report rule."""

load(
    "//internal:defines.bzl",
    "DOCKER_RUN_SCRIPT_ATTRS",
    "VIVADO_TOOLCHAIN_TYPE",
    _script_cmd = "script_cmd",
    _vivado_config = "vivado_config",
)
load(
    "//internal:providers.bzl",
    "VivadoPnrProvider",
    "VivadoSynthProvider",
)

def _tcl_word(text):
    """Returns text as one braced TCL word."""
    for char in ["{", "}", "\\"]:
        if char in text:
            fail("a path with a brace or a backslash can not be written into the TCL file: {}".format(text))
    return "{" + text + "}"

def _vivado_report_impl(ctx):
    """Implementation for the vivado_report rule.

    Args:
      ctx: The rule context.

    Returns:
      A list of providers: DefaultInfo and OutputGroupInfo.
    """
    config = _vivado_config(ctx)
    name = ctx.attr.name

    # A place and route gives the checkpoint of the routed design, and a
    # synthesis the one of the synthesized design. `vivado_synthesis` has
    # the provider of a synthesis too, but writes no checkpoint. A provider
    # may be made without its field, so both are read with a default.
    if VivadoPnrProvider in ctx.attr.checkpoint:
        dcp_file = getattr(ctx.attr.checkpoint[VivadoPnrProvider], "pnr_dcp_file", None)
    else:
        dcp_file = getattr(ctx.attr.checkpoint[VivadoSynthProvider], "synth_dcp_file", None)
    if not dcp_file:
        fail("{} has no checkpoint: `checkpoint` takes a `vivado_synthesis2` or a `vivado_place_and_route2` target".format(ctx.attr.checkpoint.label))
    script_file = ctx.file.tcl
    xdc_files = ctx.files.xdcs
    data_files = ctx.files.data
    out_files = ctx.outputs.outs

    # The names of `outs` as they are written in the BUILD file.
    out_names = [label.name for label in ctx.attr.outs]

    # Generate `tcl_file`, the script that Vivado runs: it opens the
    # checkpoint and then sources the report script.
    tcl_file = ctx.actions.declare_file("{}.report.tcl".format(name))
    ctx.actions.expand_template(
        template = ctx.file._batch_template,
        output = tcl_file,
        substitutions = {
            "{{LABEL}}": "//{}:{}".format(ctx.label.package, name),
            "{{CHECKPOINT}}": _tcl_word(dcp_file.path),
            "{{XDCS}}": "\n".join([
                "read_xdc {}".format(_tcl_word(f.path))
                for f in xdc_files
            ]),
            "{{OUTS}}": "\n".join([
                "    {} {}".format(_tcl_word(out_name), _tcl_word(f.path))
                for (out_name, f) in zip(out_names, out_files)
            ]),
            "{{DATA}}": "\n".join([
                "    {} {}".format(_tcl_word(f.short_path), _tcl_word(f.path))
                for f in data_files
            ]),
            "{{SCRIPT}}": _tcl_word(script_file.path),
        },
    )

    # Prepare the runner.
    runner = config.runner
    env = ctx.attr.env
    mounts = {}
    if ctx.attr.mount:
        mounts.update(ctx.attr.mount)
    mounts.update({
        "/tmp/.X11-unix": "/tmp/.X11-unix:ro",
    })

    output_dir_path = "_report.work.{}".format(name)
    output_dir = ctx.actions.declare_directory(output_dir_path)
    cache_dir_rpath = "_report.cache.{}".format(name)
    cache_dir = ctx.actions.declare_directory(cache_dir_rpath)

    script = _script_cmd(
        runner.executable.path,
        output_dir.path,
        cache_dir.path,
        envs = ",".join(["{}={}".format(k, v) for (k, v) in env.items()]),
        mounts = ",".join(["{}:{}".format(k, v) for (k, v) in mounts.items()]),
        freeargs = [
            "--net=host",
            "-e",
            "HOME=/work",
        ],
        container = config.container,
    )

    logfile = ctx.actions.declare_file("{}.log".format(name))

    # Vivado is told to write no vivado.log and no vivado.jou: they would
    # land in the execution root, where report actions that run without a
    # sandbox share them. `logfile` has the same text.
    # The step that wrote the checkpoint is no part of this action: a
    # change of the report script, of `xdcs` or of `data` runs this action
    # again, and the checkpoint comes from the cache.
    ctx.actions.run_shell(
        progress_message = "Vivado Report {}".format(name),
        inputs = [tcl_file, dcp_file, script_file] + xdc_files + data_files,
        outputs = out_files + [logfile, output_dir, cache_dir],
        tools = [runner, ctx.executable._failure_report],
        mnemonic = "VREPORT",
        command = """\
            mkdir -p {cache} &&
            mkdir -p {work} && \
            {script} \
            LD_LIBRARY_PATH="{vivado_path}/lib/lnx64.o" \
            {vivado_path}/bin/setEnvAndRunCmd.sh vivado \
                -notrace -nolog -nojournal -mode batch -source {report_tcl} \
                2>&1 > {name} || {report} {name}
        """.format(
            report = ctx.executable._failure_report.path,
            script = script,
            vivado_path = config.vivado_path,
            report_tcl = tcl_file.path,
            cache = cache_dir.path,
            work = output_dir.path,
            name = logfile.path,
        ),
    )

    return [
        DefaultInfo(
            # The reports, plus the log.
            files = depset(out_files + [logfile]),
        ),
        OutputGroupInfo(
            # The script that Vivado runs. Building it runs no Vivado.
            tcl = depset([tcl_file]),
        ),
    ]

vivado_report = rule(
    implementation = _vivado_report_impl,
    toolchains = [VIVADO_TOOLCHAIN_TYPE],
    doc = """Runs a TCL report script on the checkpoint of a synthesis, or of a place and route.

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
""",
    attrs = DOCKER_RUN_SCRIPT_ATTRS | {
        "checkpoint": attr.label(
            doc = "The `vivado_synthesis2` or `vivado_place_and_route2` target whose checkpoint is opened",
            mandatory = True,
            providers = [[VivadoSynthProvider], [VivadoPnrProvider]],
        ),
        "tcl": attr.label(
            doc = "The TCL report script, sourced after the checkpoint is open and `xdcs` are read",
            mandatory = True,
            allow_single_file = [".tcl"],
        ),
        "outs": attr.output_list(
            doc = "The files that the script writes. The script finds the path of each in the TCL array `report_out`, by the name given here",
            mandatory = True,
            allow_empty = False,
        ),
        "xdcs": attr.label_list(
            doc = "Constraint files that the checkpoint lacks, read in this order after the checkpoint is open. The checkpoint has the constraints of the step that wrote it, and of the steps before; do not list those again",
            allow_files = True,
        ),
        "data": attr.label_list(
            doc = "Other files that the script reads, such as a TCL file that it sources. The script finds the path of each in the TCL array `report_data`, by its path in the workspace",
            allow_files = True,
        ),
        "_batch_template": attr.label(
            doc = "report template",
            default = Label("//build/vivado:report_batch.tcl.template"),
            allow_single_file = True,
        ),
        "_failure_report": attr.label(
            doc = "What a failed run writes to the console: its errors and the end of its log",
            default = Label("//internal:failure_report"),
            executable = True,
            cfg = "exec",
        ),
    },
)
