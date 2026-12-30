// lrm: 12.4 6.5
// expect: error
// kind: semantic
// error-line: 11
// A condition of x is false, so the else statement is run.
module m #(logic N = 1'bx);
  logic v;
  assign v = 1;
  initial
    if (N) ;
    else v = 0;
endmodule
module top;
  m u ();
endmodule
