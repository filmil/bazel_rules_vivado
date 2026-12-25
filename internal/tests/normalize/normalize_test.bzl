"""Analysis tests: normalize_sources on vivado_synthesis2 and
vivado_place_and_route2."""

load("@bazel_skylib//lib:unittest.bzl", "analysistest", "asserts")

def _actions(env, mnemonic):
    return [a for a in analysistest.target_actions(env) if a.mnemonic == mnemonic]

def _paths(action):
    return [f.short_path for f in action.inputs.to_list()]

def _on_test_impl(ctx):
    env = analysistest.begin(ctx)
    norm = _actions(env, "HdlNorm")
    asserts.equals(env, 2, len(norm), "expected copies of top.v and top.xdc")
    links = _actions(env, "Symlink")
    asserts.equals(env, 2, len(links), "expected links to rom.mem and extra.dat")
    synth = _actions(env, "VSYN2")
    asserts.equals(env, 1, len(synth), "expected one VSYN2 action")
    if synth:
        inputs = _paths(synth[0])
        pkg = "internal/tests/normalize"
        tree = pkg + "/synth_on_normalized/" + pkg
        for name in ["top.v", "top.xdc", "rom.mem", "extra.dat"]:
            asserts.true(env, tree + "/" + name in inputs, "no copy or link of %s in %s" % (name, inputs))

        # Vivado reads the copies, not the sources that were normalized.
        for name in ["top.v", "top.xdc"]:
            asserts.false(env, pkg + "/" + name in inputs, "source %s is an input" % name)
    return analysistest.end(env)

on_test = analysistest.make(_on_test_impl)

def _off_test_impl(ctx):
    env = analysistest.begin(ctx)
    asserts.equals(env, 0, len(_actions(env, "HdlNorm")), "no copies expected")
    asserts.equals(env, 0, len(_actions(env, "Symlink")), "no links expected")
    synth = _actions(env, "VSYN2")
    if synth:
        inputs = _paths(synth[0])
        asserts.true(env, "internal/tests/normalize/top.v" in inputs, "top.v is not an input")
    return analysistest.end(env)

off_test = analysistest.make(_off_test_impl)

def _pnr_test_impl(ctx):
    env = analysistest.begin(ctx)
    norm = _actions(env, "HdlNorm")
    asserts.equals(env, 1, len(norm), "expected a copy of pnr.xdc")
    pnr = _actions(env, "VPNR2")
    asserts.equals(env, 1, len(pnr), "expected one VPNR2 action")
    if pnr:
        inputs = _paths(pnr[0])
        pkg = "internal/tests/normalize"
        copy = pkg + "/pnr_on_normalized/" + pkg + "/pnr.xdc"
        asserts.true(env, copy in inputs, "no copy of pnr.xdc in %s" % inputs)
        asserts.false(env, pkg + "/pnr.xdc" in inputs, "source pnr.xdc is an input")
    return analysistest.end(env)

pnr_test = analysistest.make(_pnr_test_impl)

def _pnr_off_test_impl(ctx):
    env = analysistest.begin(ctx)
    asserts.equals(env, 0, len(_actions(env, "HdlNorm")), "no copies expected")
    asserts.equals(env, 0, len(_actions(env, "Symlink")), "no links expected")
    pnr = _actions(env, "VPNR2")
    asserts.equals(env, 1, len(pnr), "expected one VPNR2 action")
    if pnr:
        inputs = _paths(pnr[0])
        asserts.true(env, "internal/tests/normalize/pnr.xdc" in inputs, "pnr.xdc is not an input")
    return analysistest.end(env)

pnr_off_test = analysistest.make(_pnr_off_test_impl)

def _include_dirs_test_impl(ctx):
    env = analysistest.begin(ctx)
    gen = _actions(env, "XPRGEN")
    asserts.equals(env, 1, len(gen), "expected one XPRGEN action")
    if gen:
        argv = gen[0].argv
        dirs = [argv[i + 1] for i in range(len(argv) - 1) if argv[i] == "--include-dir"]
        asserts.equals(env, 4, len(dirs), "unexpected include directories: %s" % dirs)
        if len(dirs) == 4:
            # The copies come just before their directory, in the given
            # order, and the root of the copies comes last.
            tree = dirs[3]
            asserts.true(env, tree.endswith("/synth_include_dirs_normalized"), "last is %s" % tree)
            asserts.equals(env, ["/mount/inc", tree + "/inc", "inc"], dirs[:3])
    return analysistest.end(env)

include_dirs_test = analysistest.make(_include_dirs_test_impl)
