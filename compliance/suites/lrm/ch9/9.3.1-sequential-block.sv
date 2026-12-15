// lrm: 9.3.1 9.3.4
// expect: pass
module m;
  int x, y;
  initial begin
    x = 1;
    y = 2;
  end
  initial begin : named
    int local_v;
    local_v = 1;
  end : named
endmodule
