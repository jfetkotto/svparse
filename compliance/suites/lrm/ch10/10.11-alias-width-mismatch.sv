// lrm: 10.11
// expect: error
// kind: semantic
// error-line: 8
module m;
  wire [3:0] a;
  wire [7:0] b;
  alias a = b;
endmodule
