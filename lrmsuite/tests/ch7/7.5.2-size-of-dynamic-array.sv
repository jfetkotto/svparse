// lrm: 7.5.2 7.11
// expect: pass
// The checks run in simulation; a tool that only elaborates cannot fail them.
module m;
  int d [];
  int n;
  initial begin
    n = d.size();
    n = $size(d);
    d = new[5];
    if (d.size() != 5) $error("runtime");
  end
endmodule
