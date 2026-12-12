// lrm: 7.10 7.10.1
// expect: pass
module m;
  int q [$];
  int b [$:7];
  string s [$];
  int n;
  initial begin
    q = '{1, 2, 3};
    n = q[0];
    n = q[$];
    n = q[$-1];
    q = q[1:$];
    q = q[0:1];
    q[1] = 5;
    q = {};
    q = {q, 4};
    q = {5, q};
    q = {q, q};
  end
endmodule
