// lrm: 6.7
// expect: error
// kind: syntax
// error-line: 7
// An interconnect net takes "# delay_value", one value and no parentheses.
module m;
  interconnect #(3) a;
endmodule
