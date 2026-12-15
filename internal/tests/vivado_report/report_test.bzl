"""Analysis tests: the action of vivado_report, with its inputs and outputs,
and the targets that the rule refuses."""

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

def _no_checkpoint_test_impl(ctx):
    env = analysistest.begin(ctx)
    asserts.expect_failure(env, "has no synthesis checkpoint")
    return analysistest.end(env)

no_checkpoint_test = analysistest.make(_no_checkpoint_test_impl, expect_failure = True)

def _brace_test_impl(ctx):
    env = analysistest.begin(ctx)
    asserts.expect_failure(env, "can not be written into the TCL file")
    return analysistest.end(env)

brace_test = analysistest.make(_brace_test_impl, expect_failure = True)
