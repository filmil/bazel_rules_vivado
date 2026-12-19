"""Comment-free copies of HDL and constraint files, for cache hits.

vivado_synthesis2 and vivado_place_and_route2 give Vivado these copies,
made by //build/vivado/bin/hdlnorm, instead of the sources. An edit that
changes only comments or layout leaves the copies unchanged, so Bazel
finds the Vivado action's inputs unchanged and takes its result from the
cache.
"""

# The extensions hdlnorm understands. Any other file is used as it is.
_NORMALIZED_EXTENSIONS = ["v", "vh", "sv", "svh", "vhd", "vhdl", "xdc", "tcl"]

_COMMON_DOC = """Give Vivado comment-free copies of the {what}.

On by default. Each {each} first goes through a small tool that removes
ordinary comments, empty lines and extra whitespace, and Vivado reads its
output. An edit that changes only those leaves this action's inputs
unchanged, and Bazel takes the result from the cache instead of running
Vivado again.

{kept}The copies are under this target's `<name>_normalized` directory, which
mirrors the source tree.
{others}
Line numbers and file names change, so Vivado's messages{macros} give
those of the copy. A Tcl `source` command, in a constraint file or a
hook, that names another constraint file by its path from the workspace
root does not find it, because only the copy is an input. Set this to
`False` to give Vivado the files as they are, for example in that case,
or to read Vivado's messages against the original lines.
"""

_HDLNORM = attr.label(
    doc = "The tool that writes the comment-free copies.",
    default = Label("//build/vivado/bin/hdlnorm"),
    executable = True,
    cfg = "exec",
)

# The attributes of vivado_synthesis2 for normalized sources.
NORMALIZE_ATTRS = {
    "normalize_sources": attr.bool(
        default = True,
        doc = _COMMON_DOC.format(
            what = "HDL and constraint files",
            each = "Verilog, SystemVerilog, VHDL, XDC and Tcl file of `srcs`, `hdrs`,\n`deps` and `xdcs`",
            kept = """Comments that start with `synthesis`, `synopsys`, `pragma`,
`translate_off`, `translate_on`, `rtl_synthesis` or `yosys` are kept, as
are strings, character literals and escaped or extended identifiers.
""",
            others = """Other files, such as include files with other extensions, memory images
and the files of `data`, are linked into that directory too, so that
relative references from the copies still resolve. The directory is also
an include directory, after those of `include_dirs`, so that includes by
a path from the workspace root resolve.
""",
            macros = ", and the SystemVerilog macros\n`` `__FILE__ `` and `` `__LINE__ ``,",
        ),
    ),
    "_hdlnorm": _HDLNORM,
}

# The attributes of vivado_place_and_route2 for normalized constraints.
NORMALIZE_XDC_ATTRS = {
    "normalize_sources": attr.bool(
        default = True,
        doc = _COMMON_DOC.format(
            what = "constraint files",
            each = "XDC and Tcl file of `xdcs`",
            kept = "",
            others = """Other files of `xdcs` are linked into that directory too, so that
relative references from the copies still resolve.
""",
            macros = "",
        ),
    ),
    "_hdlnorm": _HDLNORM,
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
    parts = [ctx.bin_dir.path, ctx.label.workspace_root, ctx.label.package]
    return "/".join([p for p in parts if p] + [normalized_dir(ctx)])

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

def normalized(ctx, files, made, link_only = False):
    """Returns comment-free copies of the files that hdlnorm understands.

    Files of other kinds, such as memory images, and directories are
    returned as they are, and a link to each is also made in the mirrored
    tree; see
    `mirrored_others`. When the target's `normalize_sources` is False,
    every file is returned as it is.

    Args:
      ctx: the rule context. The rule must include NORMALIZE_ATTRS or
        NORMALIZE_XDC_ATTRS.
      files: a list of Files.
      made: a dict, shared by all the calls of one rule implementation, from
        a path in the mirrored tree to the source and the File made there,
        so that a file listed twice is copied once.
      link_only: if True, every file is only linked into the mirrored tree,
        and returned as it is. For files that Vivado does not read as
        sources, such as `data`.

    Returns:
      A list of Files, in the same order as `files`.
    """
    if not ctx.attr.normalize_sources:
        return files
    out = []
    for src in files:
        tree = _tree_path(src)
        normalize = (not link_only and not src.is_directory and
                     src.extension.lower() in _NORMALIZED_EXTENSIONS)
        if tree in made:
            seen_src, copy, was_normalized = made[tree]
            if seen_src.path != src.path:
                fail(("normalize_sources: {} and {} have the same path in " +
                      "the mirrored tree, {}; set normalize_sources = False " +
                      "or give one of them another name").format(
                    seen_src.path,
                    src.path,
                    tree,
                ))
            if normalize and not was_normalized:
                fail(("normalize_sources: {} was linked before it was " +
                      "normalized; normalize the sources before linking " +
                      "data").format(src.path))
            out.append(copy if normalize else src)
            continue
        mirror_path = "%s/%s" % (normalized_dir(ctx), tree)
        if src.is_directory:
            copy = ctx.actions.declare_directory(mirror_path)
        else:
            copy = ctx.actions.declare_file(mirror_path)
        if normalize:
            ctx.actions.run(
                executable = ctx.executable._hdlnorm,
                arguments = [src.path, copy.path],
                inputs = [src],
                outputs = [copy],
                mnemonic = "HdlNorm",
                progress_message = "Removing the comments of %s" % src.short_path,
            )
            out.append(copy)
        else:
            ctx.actions.symlink(output = copy, target_file = src)
            out.append(src)
        made[tree] = (src, copy, normalize)
    return out

def mirrored_others(made):
    """Lists the links to files that were not normalized.

    These are inputs of the Vivado action as well, so that an include file
    or a memory image that a normalized copy names by a relative path is
    found next to it.

    Args:
      made: the dict that was passed to `normalized`.

    Returns:
      A list of Files.
    """
    return [copy for _, copy, normalize in made.values() if not normalize]
