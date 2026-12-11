// lrm: 10.11
// expect: error
// kind: semantic
module m;
  logic a;
  wire b;
  alias a = b;
endmodule
