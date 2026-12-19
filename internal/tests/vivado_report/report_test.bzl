"""Analysis tests: the action of vivado_report, with its inputs and outputs,
for the checkpoint of a synthesis and of a place and route, and the targets
that the rule refuses."""

load("@bazel_skylib//lib:unittest.bzl", "analysistest", "asserts")

def _in_order(env, command, parts):
    """Asserts that each of parts appears in command, in this order."""
    at = -1
    for part in parts:
        found = command.find(part, at + 1)
        asserts.true(env, found > at, "%r missing or out of order in: %s" % (part, command))
        if found > at:
            at = found

def _has(env, what, paths, suffix):
    """Asserts that one of paths ends with suffix."""
    asserts.true(
        env,
        len([p for p in paths if p.endswith(suffix)]) == 1,
        "%s: expected one path that ends with %r in %s" % (what, suffix, paths),
    )

def _report_action_test_impl(ctx):
    env = analysistest.begin(ctx)
    actions = [
        a
        for a in analysistest.target_actions(env)
        if a.mnemonic == "VREPORT"
    ]
    asserts.equals(env, 1, len(actions), "expected one VREPORT action")
    if not actions:
        return analysistest.end(env)
    action = actions[0]
    here = "internal/tests/vivado_report/"

    # A run_shell action: bash -c <command>, the command is the last
    # argument. Vivado runs the generated script in batch mode, the log
    # takes its output, and a failed run goes to the failure report.
    _in_order(env, action.argv[-1], [
        "setEnvAndRunCmd.sh vivado",
        "-nolog -nojournal",
        "-mode batch -source ",
        here + "report.report.tcl",
        "2>&1 > ",
        here + "report.log",
        " || ",
        "failure_report",
        here + "report.log",
    ])

    # `env` and `mount` of the target reach the runner.
    for part in ["--envs=REPORT_KIND=timing", "/opt/parts:/opt/parts:ro"]:
        asserts.true(env, part in action.argv[-1], "%r missing in: %s" % (part, action.argv[-1]))

    # The checkpoint, the generated script, the report script, the
    # constraints and the data are inputs. A change of any of them runs
    # the action again; nothing of a synthesis is in the action.
    inputs = [f.path for f in action.inputs.to_list()]
    for suffix in [
        here + "design.dcp",
        here + "report.report.tcl",
        here + "report.tcl",
        here + "extra.xdc",
        here + "blocks.tcl",
    ]:
        _has(env, "inputs", inputs, suffix)

    # Each file of `outs` and the log are outputs.
    outputs = [f.path for f in action.outputs.to_list()]
    for suffix in [
        here + "summary.rpt",
        here + "paths/worst.rpt",
        here + "report.log",
    ]:
        _has(env, "outputs", outputs, suffix)

    # The files of the target: `outs` and the log. The generated script is
    # in the output group `tcl` only.
    target = analysistest.target_under_test(env)
    asserts.equals(
        env,
        ["paths/worst.rpt", "report.log", "summary.rpt"],
        sorted([f.short_path[len(here):] for f in target[DefaultInfo].files.to_list()]),
    )
    asserts.equals(
        env,
        ["report.report.tcl"],
        [f.basename for f in target[OutputGroupInfo].tcl.to_list()],
    )
    return analysistest.end(env)

report_action_test = analysistest.make(_report_action_test_impl)

def _routed_action_test_impl(ctx):
    env = analysistest.begin(ctx)
    here = "internal/tests/vivado_report/"

    # What `vivado_place_and_route2` writes for the target `routed`.
    routed = here + "routed.pnr.dcp"

    # The generated script opens the checkpoint of the place and route.
    templates = [
        a
        for a in analysistest.target_actions(env)
        if a.mnemonic == "TemplateExpand"
    ]
    asserts.equals(env, 1, len(templates), "expected one TemplateExpand action")
    for template in templates:
        word = template.substitutions.get("{{CHECKPOINT}}", "")
        asserts.true(
            env,
            word.startswith("{") and word.endswith("/" + routed + "}"),
            "the script opens %s, not the checkpoint of the place and route" % word,
        )

    # That checkpoint is an input of the report, and the one of the
    # synthesis is not: the report runs again when the routed design
    # changes, and only then.
    actions = [
        a
        for a in analysistest.target_actions(env)
        if a.mnemonic == "VREPORT"
    ]
    asserts.equals(env, 1, len(actions), "expected one VREPORT action")
    for action in actions:
        inputs = [f.path for f in action.inputs.to_list()]
        _has(env, "inputs", inputs, "/" + routed)
        asserts.equals(
            env,
            [],
            [p for p in inputs if p.endswith(here + "design.dcp")],
            "the checkpoint of the synthesis is an input of the report",
        )
    return analysistest.end(env)

routed_action_test = analysistest.make(_routed_action_test_impl)

def _no_checkpoint_test_impl(ctx):
    env = analysistest.begin(ctx)
    asserts.expect_failure(env, "has no checkpoint")
    return analysistest.end(env)

no_checkpoint_test = analysistest.make(_no_checkpoint_test_impl, expect_failure = True)

def _no_provider_test_impl(ctx):
    env = analysistest.begin(ctx)
    asserts.expect_failure(env, "does not have mandatory providers")
    return analysistest.end(env)

no_provider_test = analysistest.make(_no_provider_test_impl, expect_failure = True)

def _brace_test_impl(ctx):
    env = analysistest.begin(ctx)
    asserts.expect_failure(env, "can not be written into the TCL file")
    return analysistest.end(env)

brace_test = analysistest.make(_brace_test_impl, expect_failure = True)
