# The report script of the tests. wrapper_test.sh runs it with tclsh and
# vivado_stub.tcl in place of Vivado, hence `record`. It sources a file of
# `data` and writes both files of `outs`, one of them in two steps.
source $::report_data(internal/tests/vivado_report/blocks.tcl)
record "report script"

set fd [open $::report_out(summary.rpt) w]
puts $fd "blocks: $blocks"
close $fd
set fd [open $::report_out(summary.rpt) a]
puts $fd "second step"
close $fd

set fd [open $::report_out(paths/worst.rpt) w]
puts $fd "worst path of each block"
close $fd
