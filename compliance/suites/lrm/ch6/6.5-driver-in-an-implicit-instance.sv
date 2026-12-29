// lrm: 6.5 23.4
// expect: error
// kind: semantic
// error-line: 9
// The implicit instance of inner drives k too.
module top (output logic k);
  assign k = 0;
  module inner;
    assign k = 1;
  endmodule
endmodule
