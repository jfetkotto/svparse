// lrm: 23.4 23.3.3.2 6.5
// expect: error
// kind: semantic
// error-line: 13
// The nested part is the one instantiated, and its port is an output.
module part (input logic o);
endmodule
module top (output logic k);
  module part (output logic o);
    assign o = 1;
  endmodule
  part u (.o(k));
  assign k = 0;
endmodule
