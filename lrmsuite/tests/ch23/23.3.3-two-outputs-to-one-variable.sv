// lrm: 23.3.3.2
// expect: error
// kind: semantic
// error-line: 9
module sub (output logic b); endmodule
module top;
  logic y;
  sub u1 (.b(y));
  sub u2 (.b(y));
endmodule
