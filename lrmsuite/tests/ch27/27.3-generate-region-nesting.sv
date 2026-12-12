// lrm: 27.3
// expect: error
// kind: syntax
// error-line: 7
module m;
  generate
    generate endgenerate
  endgenerate
endmodule
