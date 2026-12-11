// lrm: 10.11
// expect: error
// kind: semantic
module m;
  wire a;
  alias a = a;
endmodule
