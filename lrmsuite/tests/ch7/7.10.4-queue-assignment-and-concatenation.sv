// lrm: 7.10.4
// expect: pass
module m;
  int q [$] = '{1, 2};
  int a [] = '{3, 4};
  int fa [2] = '{5, 6};
  initial begin
    q = {q, 3};
    q = {0, q};
    q = {q[0:0], q[1:$]};
    q = a;
    a = q;
    q = fa;
    q = {a, fa};
  end
endmodule
