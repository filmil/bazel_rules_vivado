"""Vivado place and route2 rule."""

load(
    "//internal:normalize.bzl",
    "NORMALIZE_XDC_ATTRS",
    _mirrored_others = "mirrored_others",
    _normalized = "normalized",
)
load(
    "//internal:defines.bzl",
    "DOCKER_RUN_SCRIPT_ATTRS",
    "VIVADO_TOOLCHAIN_TYPE",
    _script_cmd = "script_cmd",
    _vivado_config = "vivado_config",
)
load(
    "//internal:providers.bzl",
    "VivadoBitstreamProvider",
    "VivadoPnrProvider",
    "VivadoSynthProvider",
)

def _vivado_place_and_route2_impl(ctx):
    """Implementation for the vivado_place_and_route2 rule.

    Args:
      ctx: The rule context.

    Returns:
      A list of providers, including DefaultInfo, VivadoBitstreamProvider
      and VivadoPnrProvider.
    """
    config = _vivado_config(ctx)
    args = ctx.actions.args()
    name = ctx.attr.name
    generator = ctx.attr._generator.files
    generator_path = generator.to_list()[0]
    inputs = []
    outputs = []

    template_file = ctx.attr._batch_template.files.to_list()[0]
    inputs += [template_file]

    tcl_file = ctx.actions.declare_file("{}.pnr.tcl".format(name))
    outputs += [tcl_file]

    input_dcp_file = ctx.attr.synthesis[VivadoSynthProvider].synth_dcp_file

    output_dcp_file = ctx.actions.declare_file("{}.pnr.dcp".format(name))
    outputs += [output_dcp_file]
    drc_report_file = ctx.actions.declare_file("{}.drc.rpt".format(name))

    timing_summary_file = ctx.actions.declare_file("{}.timing_summary.pnr.rpt".format(name))
    outputs += [timing_summary_file]
    utilization_file = ctx.actions.declare_file("{}.utilization.pnr.rpt".format(name))
    outputs += [utilization_file]
    bit_file = ctx.actions.declare_file("{}.bit".format(name))
    probes_file = ctx.actions.declare_file("{}.ltx".format(name))
    outputs += [probes_file]

    xdc_files = []
    xdc_files_paths = []
    made = {}
    for target in ctx.attr.xdcs:
        files = _normalized(ctx, target.files.to_list(), made)
        xdc_files_paths += [file.path for file in files]
        xdc_files += files
    inputs += xdc_files

    args.add("--custom-filename", tcl_file.path)
    args.add("--custom-template", template_file.path)
    args.add("--load-dcp", input_dcp_file.path)
    args.add("--save-dcp", output_dcp_file.path)
    args.add("--timing-report", timing_summary_file.path)
    args.add("--utilization-report", utilization_file.path)
    args.add("--drc-report", drc_report_file.path)
    args.add("--top-name", name)
    args.add("--bitstream", bit_file.path)
    if ctx.attr.placeholder_bitstream:
        args.add("--placeholder-bitstream")
    args.add("--probes-file", probes_file.path)
    args.add_all(xdc_files_paths, before_each = "--constraints")
    args.add("--place-design-options", ctx.attr.place_design_options)
    args.add("--route-design-options", ctx.attr.route_design_options)
    args.add_all(ctx.attr.post_place_design, before_each = "--post-place-design")
    args.add_all(ctx.attr.post_route_design, before_each = "--post-route-design")

    ctx.actions.run(
        outputs = [tcl_file],
        inputs = inputs,
        tools = [generator],
        executable = generator_path,
        arguments = [args],
        progress_message = "Vivado PNR XPRGEN {}".format(name),
        mnemonic = "XPRGEN",
    )

    # PNR step here.

    # Prepare the runner.
    runner = config.runner
    env = ctx.attr.env
    mounts = {}
    if ctx.attr.mount:
        mounts.update(ctx.attr.mount)
    mounts.update({
        "/tmp/.X11-unix": "/tmp/.X11-unix:ro",
    })

    output_dir_path = "_pnr.work.{}".format(name)
    output_dir = ctx.actions.declare_directory(output_dir_path)
    cache_dir_rpath = "_pnr.cache.{}".format(name)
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

    outputs = [output_dcp_file, drc_report_file, timing_summary_file, utilization_file, bit_file, probes_file]
    inputs = [tcl_file, input_dcp_file] + xdc_files + _mirrored_others(made)
    logfile = ctx.actions.declare_file("{}.log".format(ctx.attr.name))
    script_file = ctx.actions.declare_file("{}.script".format(ctx.attr.name))
    ctx.actions.write(script_file, content = script)
    pnr_binary = ctx.executable._pnr

    ctx.actions.run_shell(
        progress_message = "Vivado Place and Route(2): {}".format(name),
        inputs = inputs + [script_file],
        outputs = outputs + [output_dir, cache_dir, logfile],
        tools = [runner, pnr_binary, ctx.executable._failure_report],
        mnemonic = "VPNR2",
        command = """\
            {pnr_binary} --script-file={script} \
                --cache-dir={cache} \
                --work-dir={work} \
                --vivado-path={vivado_path} \
                --tcl-file={tcl} \
                2>&1 > {name} || {report} {name}
        """.format(
            report = ctx.executable._failure_report.path,
            pnr_binary = pnr_binary.path,
            script = script_file.path,
            vivado_path = config.vivado_path,
            tcl = tcl_file.path,
            cache = cache_dir.path,
            work = output_dir.path,
            name = logfile.path,
        ),
    )
    return [
        DefaultInfo(files = depset([
            bit_file,
            probes_file,
            utilization_file,
            timing_summary_file,
            drc_report_file,
            output_dcp_file,
            logfile,
        ])),
        VivadoBitstreamProvider(
            bitstream = bit_file,
            probes = probes_file,
        ),
        # For `vivado_report`: the checkpoint of the routed design.
        VivadoPnrProvider(
            pnr_dcp_file = output_dcp_file,
        ),
    ]

vivado_place_and_route2 = rule(
    implementation = _vivado_place_and_route2_impl,
    toolchains = [VIVADO_TOOLCHAIN_TYPE],
    attrs = DOCKER_RUN_SCRIPT_ATTRS | NORMALIZE_XDC_ATTRS | {
        "synthesis": attr.label(
            doc = "The mandatory synth2 target to use",
            mandatory = True,
            providers = [VivadoSynthProvider],
        ),
        "xdcs": attr.label_list(
            doc = "Constraint files",
        ),
        "place_design_options": attr.string(
            default = "",
            doc = "Additional options to pass to the `place_design` command in Vivado",
        ),
        "route_design_options": attr.string(
            default = "",
            doc = "Additional options to pass to the `route_design` command in Vivado",
        ),
        "post_place_design": attr.string_list(
            default = [],
            doc = "TCL commands, one per line, to add after `place_design` command in Vivado",
        ),
        "post_route_design": attr.string_list(
            default = [],
            doc = "TCL commands, one per line, to add after `route_design` command in Vivado",
        ),
        "placeholder_bitstream": attr.bool(
            default = False,
            doc = """When `write_bitstream` fails, write a text placeholder as the `.bit` and succeed.

By default a failed `write_bitstream`, for example on a DRC violation or a
missing IP licence, fails the build. Set this only for a target that is
meant to be checked through place and route without a licence for all of
its IP. The placeholder is not a bitstream, and `vivado_program_device`
refuses it.""",
        ),
        "_generator": attr.label(
            doc = "xprgen binary",
            default = Label("//build/vivado/bin/xprgen"),
            executable = True,
            cfg = "host",
        ),
        "_pnr": attr.label(
            doc = "pnr binary",
            default = Label("//build/vivado:pnr"),
            executable = True,
            cfg = "host",
        ),
        "_batch_template": attr.label(
            doc = "pnr template",
            default = Label("//build/vivado:pnr_batch_tcl_template"),
        ),
        "_failure_report": attr.label(
            doc = "What a failed run writes to the console: its errors and the end of its log",
            default = Label("//internal:failure_report"),
            executable = True,
            cfg = "exec",
        ),
    },
)
