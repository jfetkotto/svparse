// lrm: 23.2.3
// expect: error
// kind: semantic
// error-line: 5
module m #(parameter int P = 1, parameter int P = 2) (); endmodule
