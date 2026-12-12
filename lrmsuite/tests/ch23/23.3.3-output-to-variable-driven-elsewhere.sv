// lrm: 23.3.3.2
// expect: error
// kind: semantic
// error-line: 10
// A variable driven by an output port cannot also be assigned procedurally.
module sub (output logic b); endmodule
module top;
  logic y;
  sub u (.b(y));
  initial y = 1'b0;
endmodule
