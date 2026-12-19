"""A checkpoint that is any file, so a report target can be analysed and
its TCL written without a synthesis behind it. Without `dcp` it is what
`vivado_synthesis` gives: the provider, and no checkpoint in it.

Also two targets that have no checkpoint to give: the provider of a place
and route without its field, and a bitstream alone, which is what the old
`vivado_place_and_route` gives."""

load(
    "//internal:providers.bzl",
    "VivadoBitstreamProvider",
    "VivadoPnrProvider",
    "VivadoSynthProvider",
)

def _fake_checkpoint_impl(ctx):
    if not ctx.file.dcp:
        return [VivadoSynthProvider(probes = None)]
    return [
        DefaultInfo(files = depset([ctx.file.dcp])),
        VivadoSynthProvider(synth_dcp_file = ctx.file.dcp, probes = None),
    ]

fake_checkpoint = rule(
    implementation = _fake_checkpoint_impl,
    attrs = {"dcp": attr.label(allow_single_file = True)},
)

def _fake_routed_no_checkpoint_impl(_ctx):
    return [VivadoPnrProvider()]

fake_routed_no_checkpoint = rule(
    implementation = _fake_routed_no_checkpoint_impl,
)

def _fake_bitstream_impl(ctx):
    return [VivadoBitstreamProvider(bitstream = ctx.file.bit, probes = None)]

fake_bitstream = rule(
    implementation = _fake_bitstream_impl,
    attrs = {"bit": attr.label(allow_single_file = True, mandatory = True)},
)
