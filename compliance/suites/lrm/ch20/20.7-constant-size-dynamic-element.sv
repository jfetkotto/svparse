// lrm: 20.7 6.23
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic [5:0] rows[];
  localparam int N = $size(rows[0]);
endmodule
