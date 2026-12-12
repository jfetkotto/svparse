// lrm: 7.12.4
// expect: pass
module m;
  int a [] = '{5, 6, 7};
  int q [$];
  int n;
  initial begin
    q = a.find with (item.index == 1);
    q = a.find(x) with (x.index > 0);
    n = a.sum with (item.index);
    q = a.find with (item.index(1) == 0);
  end
endmodule
