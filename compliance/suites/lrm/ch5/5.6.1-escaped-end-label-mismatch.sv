// lrm: 5.6.1 9.3.4
// expect: error
// kind: syntax
// error-line: 7
module m;
  initial begin : \b1
  end : b2
endmodule
