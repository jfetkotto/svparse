// lrm: 7.8.3
// expect: pass
module m;
  class C; endclass
  int a [C];
  C c1;
  initial begin
    c1 = new;
    a[c1] = 1;
    if (a.exists(c1)) a.delete(c1);
  end
endmodule
