// lrm: 10.3.3
// expect: error
// kind: syntax
// error-line: 8
module m;
  logic a;
  wire w;
  assign #(1, 2, 3, 4) w = a;
endmodule
