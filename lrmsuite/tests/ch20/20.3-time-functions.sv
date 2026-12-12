// lrm: 20.3 20.4
// expect: pass
`timescale 1ns/1ps
module m;
  time t;
  realtime rt;
  integer s;
  initial begin
    t = $time;
    s = $stime;
    rt = $realtime;
    $printtimescale;
    $printtimescale(m);
    $timeformat;
    $timeformat(-9, 3, " ns", 10);
    t = $timeunit;
    t = $timeprecision;
    t = $timeunit(m);
    t = $timeprecision(m);
    t = $time();
  end
endmodule
