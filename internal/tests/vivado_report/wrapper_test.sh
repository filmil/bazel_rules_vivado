#!/bin/bash
# The script that vivado_report gives to Vivado, without a Vivado run.
#
# First the text: the generated script is the one in expected.report.tcl,
# once the configuration part of the output paths is taken out. Then what
# it does: tclsh runs it, with vivado_stub.tcl in place of Vivado, in a
# directory laid out like the execution root. It opens the checkpoint and
# reads the constraints before the report script runs, it fails with an
# ERROR line if the report script fails, and it fails with an ERROR line
# for each file of `outs` that the report script did not write, whatever
# the report script did to the array `report_out` and to the directory.
# Last, the script of a target without `xdcs` and `data` runs too.
#
# Needs tclsh, on Debian and Ubuntu from the package `tcl`.
#
# Usage: wrapper_test.sh <generated> <expected> <stub> <report script> <data file>
#          <generated, no xdcs and data> <its report script>
set -u
generated="$1"
expected="$2"
stub="$3"
script="$4"
data="$5"
plain_generated="$6"
plain_script="$7"
dir="${TEST_TMPDIR:-$(mktemp -d)}"
out="${dir}/out"
fail() { echo "FAIL: $*"; echo "--- output of the last run:"; cat "${out}"; exit 1; }
: > "${out}"

# The text. Output paths start with bazel-out/<configuration>/bin.
wrapper="${dir}/wrapper.tcl"
sed -e 's|bazel-out/[^/]*/bin/|BIN/|g' "${generated}" > "${wrapper}"
diff -u "${expected}" "${wrapper}" > "${out}" 2>&1 \
  || fail "the generated script differs from expected.report.tcl"

command -v tclsh > /dev/null || fail "no tclsh here; install the package tcl"

# Starts a scenario: a directory like the execution root, with the files
# that the generated script names. The report script is standard input.
world=0
new_world() {
  world=$((world + 1))
  root="${dir}/root${world}"
  mkdir -p "${root}/$(dirname "${script}")" "${root}/$(dirname "${data}")" \
    "${root}/BIN/$(dirname "${script}")/paths"
  cp "${data}" "${root}/${data}"
  cat > "${root}/${script}"
}
# Runs the generated script, or the one given, in the directory of the
# scenario.
run() { (cd "${root}" && tclsh "${stub_abs}" "${1:-${wrapper}}") > "${out}" 2>&1; }
stub_abs="$(pwd)/${stub}"
bin="BIN/$(dirname "${script}")"

# 1. The report script of the BUILD file: the run passes, the checkpoint
#    and the constraints come before the report script, and the report
#    script finds its data file and writes both files. What it writes
#    into one file in two steps is all there at the end.
new_world < "${script}"
run || fail "1: the run failed"
cat > "${dir}/calls.expected" <<CALLS
open_checkpoint $(dirname "${script}")/design.dcp
read_xdc $(dirname "${script}")/extra.xdc
report script
CALLS
diff -u "${dir}/calls.expected" "${root}/calls.log" > "${out}" 2>&1 || fail "1: wrong calls, or wrong order"
printf 'blocks: alu regfile\nsecond step\n' > "${dir}/summary.expected"
diff -u "${dir}/summary.expected" "${root}/${bin}/summary.rpt" > "${out}" 2>&1 || fail "1: wrong summary.rpt"
[ -s "${root}/${bin}/paths/worst.rpt" ] || fail "1: no paths/worst.rpt"

# 2. A report script that fails: the run fails, with an ERROR line that
#    has the message.
new_world <<'SCRIPT'
error "no such net: of_the_test"
SCRIPT
run && fail "2: the run passed with a report script that fails"
grep -q '^ERROR: the report script failed: no such net: of_the_test$' "${out}" || fail "2: no ERROR line with the message"

# 3. A report script that writes one of the two files: the run fails, and
#    names the other one only.
new_world <<'SCRIPT'
close [open $::report_out(summary.rpt) w]
SCRIPT
run && fail "3: the run passed without paths/worst.rpt"
grep -q '^ERROR: the report script did not write paths/worst.rpt, ' "${out}" || fail "3: no ERROR line for paths/worst.rpt"
grep -q 'did not write summary.rpt' "${out}" && fail "3: an ERROR line for summary.rpt, which is there"

# 4. A report script that writes nothing: an ERROR line for each file.
new_world < /dev/null
run && fail "4: the run passed without any file"
[ "$(grep -c '^ERROR: the report script did not write ' "${out}")" -eq 2 ] || fail "4: not two ERROR lines"

# 5. A report script that writes both files, and then leaves the directory
#    and drops the array: the run passes, the files are found.
new_world <<'SCRIPT'
close [open $::report_out(summary.rpt) w]
close [open $::report_out(paths/worst.rpt) w]
cd /
unset ::report_out
SCRIPT
run || fail "5: the run failed, with both files written"

# 6. The same with one file: the run fails and names the other one, by
#    the path that the BUILD file leads to.
new_world <<'SCRIPT'
close [open $::report_out(summary.rpt) w]
cd /
unset ::report_out
SCRIPT
run && fail "6: the run passed without paths/worst.rpt"
grep -q "^ERROR: the report script did not write paths/worst.rpt, expected at ${bin}/paths/worst.rpt\$" "${out}" || fail "6: no ERROR line for paths/worst.rpt"
grep -q 'did not write summary.rpt' "${out}" && fail "6: an ERROR line for summary.rpt, which is there"

# 7. A directory in the place of a file is no file.
new_world <<'SCRIPT'
close [open $::report_out(summary.rpt) w]
file mkdir $::report_out(paths/worst.rpt)
SCRIPT
run && fail "7: the run passed with a directory for paths/worst.rpt"
grep -q '^ERROR: the report script did not write paths/worst.rpt, ' "${out}" || fail "7: no ERROR line for paths/worst.rpt"

# 8. A target without `xdcs` and `data`: the generated script has no
#    read_xdc, and runs.
plain_wrapper="${dir}/plain_wrapper.tcl"
sed -e 's|bazel-out/[^/]*/bin/|BIN/|g' "${plain_generated}" > "${plain_wrapper}"
new_world < /dev/null
cp "${plain_script}" "${root}/${plain_script}"
run "${plain_wrapper}" || fail "8: the run failed"
cat > "${dir}/calls.expected" <<CALLS
open_checkpoint $(dirname "${script}")/design.dcp
plain script
CALLS
diff -u "${dir}/calls.expected" "${root}/calls.log" > "${out}" 2>&1 || fail "8: wrong calls"
[ -f "${root}/${bin}/plain.rpt" ] || fail "8: no plain.rpt"

echo PASS
