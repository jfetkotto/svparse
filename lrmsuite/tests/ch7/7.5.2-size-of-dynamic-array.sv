// lrm: 7.5.2 7.11
// expect: pass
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
