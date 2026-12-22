// lrm: 8.25 6.20.2
// expect: pass
// A parameter left at its default and the same value written out give one
// specialization (8.25 b): the values are the same and so are their types,
// for a typed parameter, one with no type, one declared only signed, and a
// type parameter.
module m;
  class C #(int N = 5, parameter U = 5, parameter signed S = 4'd5, type T = byte);
    int v = N + U + S;
    T t;
  endclass
  C #() a;
  C #(5, 5, 4'd5, byte) b;
  C #(.U(5)) c;
  initial begin
    a = new; b = a; c = b;
  end
endmodule
