# The report script of the targets without `xdcs` and `data`: it reads no
# file, and writes the one file of `outs`.
record "plain script"
close [open $::report_out(plain.rpt) w]
