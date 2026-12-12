// lrm: A.9.2
// expect: pass
// One-line and block comments, anywhere white space may be.
// Single line comment
/* block
   comment */
module m;
  int x1 /* mid */ = 1; // trailing
endmodule
