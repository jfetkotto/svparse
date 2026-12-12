// lrm: 7.11
// expect: pass
// A dimension that does not exist gives x (it is not an error).
module m;
  logic [7:0] v;
  localparam int X = $size(v, 3);
endmodule
