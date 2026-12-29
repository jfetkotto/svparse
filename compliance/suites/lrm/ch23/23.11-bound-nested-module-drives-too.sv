// lrm: 23.11 23.4 6.5
// expect: error
// kind: semantic
// error-line: 9
// As if u were written at the end of top, where inner is declared.
module top (output logic k);
  assign k = 0;
  module inner;
    assign k = 1;
  endmodule
endmodule
bind top inner u ();
