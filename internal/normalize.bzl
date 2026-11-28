"""Comment-free copies of HDL and constraint files, for cache hits.

vivado_synthesis2 and vivado_place_and_route2 give Vivado these copies,
made by //build/vivado/bin/hdlnorm, instead of the sources. An edit that
changes only comments or layout leaves the copies unchanged, so Bazel
finds the Vivado action's inputs unchanged and takes its result from the
cache.
"""

# The extensions hdlnorm understands. Any other file is used as it is.
_NORMALIZED_EXTENSIONS = ["v", "vh", "sv", "svh", "vhd", "vhdl", "xdc", "tcl"]

NORMALIZE_ATTRS = {
    "normalize_sources": attr.bool(
        default = True,
        doc = """Give Vivado comment-free copies of the HDL and constraint files.

On by default. Each Verilog, SystemVerilog, VHDL and XDC file first goes
through a small tool that removes ordinary comments, empty lines and
extra whitespace, and Vivado reads its output. An edit that changes only
those leaves this action's inputs unchanged, and Bazel takes the result
from the cache instead of running Vivado again.

Comments that start with `synthesis`, `synopsys`, `pragma`,
`translate_off`, `translate_on`, `rtl_synthesis` or `yosys` are kept, as
are strings, character literals and escaped or extended identifiers.
Line numbers are not kept: Vivado's messages name the copy, under this
target's `<name>_normalized` directory, which mirrors the source tree.
Set this to `False` to give Vivado the files as they are.
""",
    ),
    "_hdlnorm": attr.label(
        doc = "The tool that writes the comment-free copies.",
        default = Label("//build/vivado/bin/hdlnorm"),
        executable = True,
        cfg = "exec",
    ),
}

def normalized_dir(ctx):
    """Names the directory, relative to the package, of the copies.

    Args:
      ctx: the rule context.

    Returns:
      The directory name, `<target name>_normalized`.
    """
    return ctx.label.name + "_normalized"

def normalized_tree_path(ctx):
    """Gives the execution-root path of the copies' directory.

    Args:
      ctx: the rule context.

    Returns:
      The path, under the output directory, that mirrors the execution
      root for this target's copies.
    """
    pkg = ctx.label.package
    root = ctx.bin_dir.path + ("/" + pkg if pkg else "")
    return root + "/" + normalized_dir(ctx)

def _tree_path(src):
    """Gives a file's path inside the mirrored tree.

    Args:
      src: a File.

    Returns:
      The file's path relative to the execution root, as `external/...`
      for a file of another repository, without the output directory
      prefix of a generated file.
    """
    if src.short_path.startswith("../"):
        return "external/" + src.short_path[3:]
    return src.short_path

def normalized(ctx, files, made):
    """Returns comment-free copies of the files that hdlnorm understands.

    Files of other kinds, such as memory images, are returned as they are.
    When the target's `normalize_sources` is False, every file is.

    Args:
      ctx: the rule context. The rule must include NORMALIZE_ATTRS.
      files: a list of Files.
      made: a dict, shared by all the calls of one rule implementation, from
        a source's path to its copy, so that a file listed twice is copied
        once.

    Returns:
      A list of Files, in the same order as `files`.
    """
    if not ctx.attr.normalize_sources:
        return files
    out = []
    for src in files:
        if src.extension.lower() not in _NORMALIZED_EXTENSIONS:
            out.append(src)
            continue
        if src.path in made:
            out.append(made[src.path])
            continue
        copy = ctx.actions.declare_file("%s/%s" % (normalized_dir(ctx), _tree_path(src)))
        ctx.actions.run(
            executable = ctx.executable._hdlnorm,
            arguments = [src.path, copy.path],
            inputs = [src],
            outputs = [copy],
            mnemonic = "HdlNorm",
            progress_message = "Removing the comments of %s" % src.short_path,
        )
        made[src.path] = copy
        out.append(copy)
    return out
