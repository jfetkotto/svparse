// lrm: 10.11
// expect: error
// kind: syntax
// error-line: 7
module m;
  wire a;
  alias a;
endmodule
