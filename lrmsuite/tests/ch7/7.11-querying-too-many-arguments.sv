// lrm: 7.11 20.7
// expect: error
// kind: semantic
module m;
  logic [7:0] v;
  localparam int X = $size(v, 1, 2);
endmodule
