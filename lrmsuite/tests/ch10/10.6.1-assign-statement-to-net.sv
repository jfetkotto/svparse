// lrm: 10.6.1
// expect: error
// kind: semantic
// error-line: 8
// The procedural "assign" statement applies to variables; force applies to nets.
module m;
  wire w;
  initial assign w = 1'b1;
endmodule
