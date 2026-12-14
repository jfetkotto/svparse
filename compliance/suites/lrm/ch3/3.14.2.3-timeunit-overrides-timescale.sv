// lrm: 3.14.2.3
// expect: pass
// A timeunit in a module takes precedence over the `timescale in effect, so
// $timeunit reports the module's own unit when the simulation runs.
`timescale 1us/1ns
module m;
  timeunit 1ns;
  timeprecision 1ps;
  initial begin
    if ($timeunit != -9) $error("timeunit is 10**%0d", $timeunit);
    if ($timeprecision != -12) $error("timeprecision is 10**%0d", $timeprecision);
  end
endmodule
module n;
  initial if ($timeunit != -6) $error("the `timescale applies to n");
endmodule
