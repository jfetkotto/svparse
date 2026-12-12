// lrm: 20.4.1
// expect: pass
module m;
  int u, p;
  initial begin
    u = $timeunit;
    p = $timeprecision;
    u = $timeunit(m);
    p = $timeprecision($root);
  end
endmodule
