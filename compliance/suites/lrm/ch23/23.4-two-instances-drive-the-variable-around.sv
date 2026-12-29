// lrm: 23.4 6.5
// expect: error
// kind: semantic
// error-line: 8
// Each instance of i has a continuous assignment to the one v.
module top (output logic v);
  module i;
    assign v = 1;
  endmodule
  i a ();
  i b ();
endmodule
