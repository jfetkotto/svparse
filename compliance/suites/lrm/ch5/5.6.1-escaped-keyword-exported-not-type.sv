// lrm: 5.6.1 26.6
// expect: pass
// A package variable named by an escaped keyword, exported through another
// package, does not hide the built-in type of the same characters.
package p;
  logic \int ;
endpackage
package q;
  import p::\int ;
  export p::\int ;
endpackage
module m;
  import q::*;
  int y;
  initial y = \int ;
endmodule
