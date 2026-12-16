// lrm: 26.3
// expect: error
// kind: syntax
// error-line: 10
// A package import in an extern header ends with its semicolon.
package p;
  typedef logic [3:0] t;
endpackage

extern module m import p::* (input t a);
module m (.*);
endmodule
