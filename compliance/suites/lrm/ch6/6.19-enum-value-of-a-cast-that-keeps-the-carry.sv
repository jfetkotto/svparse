// lrm: 6.19 6.24.1
// expect: error
// kind: semantic
// error-line: 8
// The cast is worked out in 8 bits, so its value is 16, which 4 bits do not
// hold.
module m;
  typedef enum logic [3:0] {A = 8'(4'hf + 4'h1)} e;
  localparam e E = A;
endmodule
