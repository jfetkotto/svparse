// lrm: 10.10.1
// expect: pass
module m;
  int a [3];
  int b [3];
  initial begin
    a = {1, 2, 3};
    b = '{1, 2, 3};
  end
endmodule
