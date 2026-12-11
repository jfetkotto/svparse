// lrm: 18.8
// expect: pass
module m;
  class C; rand int a; rand int arr [2]; endclass
  C c;
  int n;
  initial begin
    c = new;
    c.rand_mode(0);
    c.rand_mode(1);
    c.a.rand_mode(0);
    n = c.a.rand_mode();
    c.arr.rand_mode(1);
  end
endmodule
