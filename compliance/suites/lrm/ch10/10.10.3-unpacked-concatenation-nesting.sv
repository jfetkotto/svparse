// lrm: 10.10.3
// expect: pass
module m;
  int a [2];
  int b [4];
  initial begin
    a = {1, 2};
    b = {a, a};
  end
endmodule
