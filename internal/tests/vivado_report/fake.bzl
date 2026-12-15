"""A checkpoint that is any file, so a report target can be analysed and
its TCL written without a synthesis behind it."""

load("//internal:providers.bzl", "VivadoSynthProvider")

def _fake_checkpoint_impl(ctx):
    return [
        DefaultInfo(files = depset([ctx.file.dcp])),
        VivadoSynthProvider(synth_dcp_file = ctx.file.dcp, probes = None),
    ]

fake_checkpoint = rule(
    implementation = _fake_checkpoint_impl,
    attrs = {"dcp": attr.label(allow_single_file = True, mandatory = True)},
)
