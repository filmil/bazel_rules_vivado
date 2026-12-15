# GENERATED FILE, DO NOT EDIT
#
# Report runner file, for //internal/tests/vivado_report:report.

# Step 1: Open the checkpoint. It is read only: nothing here writes it.
open_checkpoint {internal/tests/vivado_report/design.dcp}

# Step 2: Add constraints files, if any. The checkpoint has those of the
# synthesis already.
# Ordering is important here, too.
read_xdc {internal/tests/vivado_report/extra.xdc}
# end: constraints files

# Step 3: What the report script may use.
# report_out: the path of each file of `outs`, by its name in `outs`.
array set report_out {
    {paths/worst.rpt} {BIN/internal/tests/vivado_report/paths/worst.rpt}
    {summary.rpt} {BIN/internal/tests/vivado_report/summary.rpt}
}
# report_data: the path of each file of `data`, by its path in the workspace.
array set report_data {
    {internal/tests/vivado_report/blocks.tcl} {internal/tests/vivado_report/blocks.tcl}
}

# Step 4: Run the report script. An error in it fails the run.
if { [catch { source {internal/tests/vivado_report/report.tcl} } err] } {
    puts "ERROR: the report script failed: $err"
    puts $::errorInfo
    exit 1
}

# Step 5: Every file of `outs` must be there now.
set report_missing 0
foreach report_name [lsort [array names report_out]] {
    if { ![file exists $report_out($report_name)] } {
        puts "ERROR: the report script did not write $report_name, expected at $report_out($report_name)"
        set report_missing 1
    }
}
if { $report_missing } {
    exit 1
}
