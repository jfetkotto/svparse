// lrm: 27.3
// expect: error
// kind: syntax
module m;
  generate
    generate endgenerate
  endgenerate
endmodule
