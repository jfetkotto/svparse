// lrm: 8.25 10.8
// expect: error
// kind: semantic
// error-line: 14
// A value given to a class parameter with an explicit type is an
// assignment-like context (10.8), so 8'hFF + 8'h01 is evaluated 32 bits wide
// for an int parameter: 256, not 0. C#(8'hFF + 8'h01) is C#(256) and not
// C#(0) (8.25 b).
module m;
  class C #(int N = 0); int v = N; endclass
  C #(8'hFF + 8'h01) a; C #(256) b; C #(0) c;
  initial begin
    a = new; b = a;
    c = a;
  end
endmodule
