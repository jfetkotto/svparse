// lrm: 11.8 11.8.1 11.8.2 11.8.3
// expect: pass
module m;
  localparam logic [3:0] A = 4'd9;
  localparam logic [3:0] B = 4'd9;
  localparam logic [4:0] X = A + B;
  localparam logic [4:0] Y = (A + B) / 2;
  localparam logic [4:0] Z = {1'b0, A} + B;
  localparam int      W = A * B;
  if (X !== 5'd18 || Y !== 5'd9 || Z !== 5'd18) $error("context %0d %0d %0d", X, Y, Z);
  if (W != 81) $error("32 bit context %0d", W);
endmodule
