// lrm: 10.10
// expect: pass
module m;
  int a [3];
  int q [$];
  int d [];
  int one, two;
  initial begin
    a = {1, 2, 3};
    q = {one, two};
    d = {a, 4};
    q = {q, d};
    d = {};
  end
endmodule
