// lrm: 5.6.1 26.3
// expect: pass
// A package variable named by an escaped keyword, imported by name or by a
// wildcard, does not hide the built-in type of the same characters.
package p;
  logic \int ;
  logic \bit ;
endpackage
module by_name;
  import p::\int ;
  int y;
  initial y = \int ;
endmodule
module by_wildcard;
  import p::*;
  int y;
  bit z;
  initial begin
    y = \int ;
    z = \bit ;
  end
endmodule
