// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 9
// "The text specified for macro text shall not be split across" an identifier,
// a keyword or a number.
`define N 5
module top;
  localparam int P = 1`N;
  if (P != 15) $error("P is %0d", P);
endmodule
