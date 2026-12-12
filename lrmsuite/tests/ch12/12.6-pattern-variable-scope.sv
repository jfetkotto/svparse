// lrm: 12.6.2
// expect: error
// kind: semantic
// error-line: 10
// A pattern variable is visible only in the guarded statement, not the else.
module m;
  typedef union tagged { int I; } u_t;
  u_t u; int r;
  initial begin
    if (u matches tagged I .n) r = 1; else r = n;
  end
endmodule
