// lrm: 10.11
// expect: error
// kind: semantic
module m;
  wire [3:0] a;
  wire [7:0] b;
  alias a = b;
endmodule
