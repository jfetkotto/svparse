// lrm: 13.5 8.23
// expect: error
// kind: semantic
// error-line: 10
// C::v is a static property of the class C, not a method (Syntax 13-3).
class C;
  static int v;
endclass
module m;
  initial C::v(1);
endmodule
