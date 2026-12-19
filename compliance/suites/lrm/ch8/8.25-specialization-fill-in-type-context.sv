// lrm: 8.25 10.8
// expect: pass
// '1 and 'x given to a class parameter with an explicit type fill the
// parameter's type (10.8, 5.7.1): C#('1) of an int parameter is C#(-1), and
// L#('x) of a 4-bit one is L#(4'bx) (8.25 b).
module m;
  class C #(int N = 0); int v = N; endclass
  class L #(logic [3:0] N = 1); logic [3:0] v = N; endclass
  C #('1) a; C #(-1) b;
  L #('x) c; L #(4'bx) d;
  initial begin
    a = new; b = a;
    c = new; d = c;
  end
endmodule
