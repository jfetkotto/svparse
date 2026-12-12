// lrm: 10.11
// expect: error
// kind: semantic
// error-line: 8
module m;
  logic a;
  wire b;
  alias a = b;
endmodule
