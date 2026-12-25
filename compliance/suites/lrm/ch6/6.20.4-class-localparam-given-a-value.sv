// lrm: 6.20.4
// expect: error
// kind: semantic
// error-line: 13
//
// q is local, as every parameter declared in the body of a class.
class C #(int p = 1);
  localparam int q = p;
  typedef logic [p:0] t;
  static function int f(); return p; endfunction
endclass
module m;
  C#(.q(1)) c;
  initial c = new;
endmodule
