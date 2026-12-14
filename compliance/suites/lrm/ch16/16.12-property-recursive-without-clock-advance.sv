// lrm: 16.12.17
// expect: error
// kind: semantic
// error-line: 7
// A recursive property needs a clock advance before the recursive call.
module m (input logic a);
  property p; a and p; endproperty
endmodule
