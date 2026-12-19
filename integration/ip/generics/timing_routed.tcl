# Report script of :timing_routed. The checkpoint of :pnr, the routed
# design, is open when this runs. `report_out` has the path of each file
# of `outs`.
report_route_status -file $::report_out(route_status.rpt)
report_timing_summary -file $::report_out(timing_routed_summary.rpt)
