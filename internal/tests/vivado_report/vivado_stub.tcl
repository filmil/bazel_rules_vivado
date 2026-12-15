# Stands in for Vivado in wrapper_test.sh: the commands of Vivado that the
# generated script calls write their call into calls.log, and do nothing
# else.
#
# Usage: tclsh vivado_stub.tcl <generated script>
proc record {line} {
    set fd [open calls.log a]
    puts $fd $line
    close $fd
}
proc open_checkpoint {path} { record "open_checkpoint $path" }
proc read_xdc {path} { record "read_xdc $path" }

source [lindex $argv 0]
