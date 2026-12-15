// lrm: 10.11
// expect: error
// kind: semantic
// error-line: 7
module m;
  wire a;
  alias a = a;
endmodule
