// lrm: 22.5.1 5.8
// expect: error
// kind: syntax
// error-line: 10
// A time literal is a number "followed without a space by a time unit" (5.8),
// and "The text specified for macro text shall not be split across" a number.
`define UNIT ns
module top;
  int x;
  initial #10`UNIT x = 1;
endmodule
