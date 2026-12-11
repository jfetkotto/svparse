// lrm: 16.12
// expect: error
// kind: semantic
module m (input logic a);
  property p; a; endproperty : q
endmodule
