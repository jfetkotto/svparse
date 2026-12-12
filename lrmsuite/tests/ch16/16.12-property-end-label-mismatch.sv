// lrm: 16.12
// expect: error
// kind: semantic
// error-line: 6
module m (input logic a);
  property p; a; endproperty : q
endmodule
