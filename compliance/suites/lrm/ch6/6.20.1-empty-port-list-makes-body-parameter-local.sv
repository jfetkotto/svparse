// lrm: 6.20.1
// expect: error
// kind: semantic
// error-line: 10
// An empty parameter port list still makes the parameters of the body local.
module m #();
  parameter int B = 1;
endmodule
module n;
  m #(.B(5)) c ();
endmodule
