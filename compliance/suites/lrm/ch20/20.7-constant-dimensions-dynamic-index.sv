// lrm: 20.7 6.23
// expect: error
// kind: semantic
// error-line: 8
module m;
  int indices[$];
  logic [5:0] rows[4];
  localparam int D = $dimensions(rows[indices[0]]);
endmodule
