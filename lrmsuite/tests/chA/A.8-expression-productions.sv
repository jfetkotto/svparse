// lrm: A.8
// expect: pass
module m;
  int a = 1, b = 2, c;
  int q [$] = {1, 2};
  initial begin
    c = a + b * (a - b);
    c = a ? b : 3;
    c = {a[0], b[1]};
    c = {2{a[0]}};
    c = q[0] inside {1, 2};
    c = int'(1.5);
  end
endmodule
