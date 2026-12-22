// lrm: 13.5 8.4
// expect: error
// kind: semantic
// error-line: 12
// h.v is a property of the object h refers to, not a method (Syntax 13-3,
// method_call).
class C;
  int v;
endclass
module m;
  C h = new;
  initial h.v(1);
endmodule
