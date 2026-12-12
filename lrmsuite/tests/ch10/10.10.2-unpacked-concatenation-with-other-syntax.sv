// lrm: 10.10.2
// expect: pass
module m;
  int q [$];
  int a [2];
  initial begin
    q = {1, 2};
    a = {q[0], q[1]};
  end
endmodule
