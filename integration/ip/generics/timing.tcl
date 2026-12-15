# Report script of :timing. The checkpoint of :synth is open when this
# runs. `report_out` has the path of each file of `outs`.
report_timing_summary -file $::report_out(timing_summary.rpt)
report_timing -max_paths 10 -file $::report_out(timing_paths.rpt)
